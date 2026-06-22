#!/usr/bin/env python3
"""
Прототип: конвертация .md -> .docx с inline-форматированием и рендерингом формул.
Поддерживает: **жирный**, *курсив*, `код`, $формулы$ (через pandoc → OMML),
[ссылки](url), ```код-блоки```, списки, таблицы, mermaid, PNG.
"""
import os
import re
import subprocess
import tempfile
import functools
from pathlib import Path
from lxml import etree

from docx import Document
from docx.shared import Pt, Mm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement
from docx.oxml.ns import qn


# ---------------------------------------------------------------------------
# Document setup (ГОСТ)
# ---------------------------------------------------------------------------

def setup_document():
    doc = Document()
    section = doc.sections[0]
    section.page_width = Mm(210)
    section.page_height = Mm(297)
    section.left_margin = Mm(25)
    section.right_margin = Mm(20)
    section.top_margin = Mm(20)
    section.bottom_margin = Mm(20)

    style = doc.styles['Normal']
    font = style.font
    font.name = 'Times New Roman'
    font.size = Pt(14)
    font.color.rgb = RGBColor(0, 0, 0)

    pf = style.paragraph_format
    pf.line_spacing = 1.5
    pf.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    pf.first_line_indent = Mm(1.25)

    for level in range(1, 4):
        hs = doc.styles[f'Heading {level}']
        hf = hs.font
        hf.name = 'Times New Roman'
        hf.size = Pt(14)
        hf.bold = True
        hf.color.rgb = RGBColor(0, 0, 0)
        hpf = hs.paragraph_format
        hpf.line_spacing = 1.5
        hpf.alignment = WD_ALIGN_PARAGRAPH.LEFT
        hpf.first_line_indent = Mm(1.25)
        hpf.space_before = Pt(12)
        hpf.space_after = Pt(6)
    return doc


# ---------------------------------------------------------------------------
# Mermaid rendering
# ---------------------------------------------------------------------------

def render_mermaid(mermaid_code, output_path, width=800, height=600):
    with tempfile.NamedTemporaryFile(mode='w', suffix='.mmd', delete=False, encoding='utf-8') as f:
        f.write(mermaid_code)
        temp_file = f.name
    try:
        subprocess.run(
            ['mmdc', '-i', temp_file, '-o', output_path,
             '-w', str(width), '-H', str(height), '-b', 'white'],
            capture_output=True, text=True, timeout=60
        )
        return os.path.exists(output_path)
    except Exception as e:
        print(f'  Ошибка mmdc: {e}')
        return False
    finally:
        if os.path.exists(temp_file):
            os.unlink(temp_file)


# ---------------------------------------------------------------------------
# Table
# ---------------------------------------------------------------------------

def add_table(doc, headers, rows, caption=None):
    if caption:
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.first_line_indent = Mm(0)
        r = p.add_run(caption)
        r.font.size = Pt(12)
        r.font.bold = True
        r.font.name = 'Times New Roman'
    if not headers:
        return
    table = doc.add_table(rows=1 + len(rows), cols=len(headers))
    table.style = 'Table Grid'
    for i, h in enumerate(headers):
        cell = table.rows[0].cells[i]
        cell.text = h
        for cp in cell.paragraphs:
            cp.alignment = WD_ALIGN_PARAGRAPH.CENTER
            for cr in cp.runs:
                cr.font.bold = True
                cr.font.size = Pt(11)
                cr.font.name = 'Times New Roman'
    for ri, row_data in enumerate(rows):
        for ci, cell_text in enumerate(row_data):
            if ci < len(table.rows[ri + 1].cells):
                cell = table.rows[ri + 1].cells[ci]
                cell.text = str(cell_text)
                for cp in cell.paragraphs:
                    for cr in cp.runs:
                        cr.font.size = Pt(11)
                        cr.font.name = 'Times New Roman'
    doc.add_paragraph()


# ---------------------------------------------------------------------------
# LaTeX → OMML via pandoc
# ---------------------------------------------------------------------------

_MATH_CACHE = {}

def latex_to_omml(latex_formula, is_display=False):
    """
    Конвертирует LaTeX-формулу в OMML XML (родной math-объект Word)
    через pandoc. Результат кэшируется.
    Возвращает lxml Element (m:oMath) или None.
    """
    key = (latex_formula, is_display)
    if key in _MATH_CACHE:
        return _MATH_CACHE[key]

    ns_m = 'http://schemas.openxmlformats.org/officeDocument/2006/math'
    result = None
    try:
        with tempfile.TemporaryDirectory() as tmpdir:
            if is_display:
                md = f'Test\n\n$${latex_formula}$$\n\nTest'
            else:
                md = f'Test ${latex_formula}$ Test'

            md_file = os.path.join(tmpdir, 'f.md')
            docx_file = os.path.join(tmpdir, 'f.docx')
            with open(md_file, 'w', encoding='utf-8') as f:
                f.write(md)

            r = subprocess.run(
                ['pandoc', md_file, '-o', docx_file,
                 '--from', 'markdown', '--to', 'docx'],
                capture_output=True, text=True, timeout=30
            )
            if r.returncode == 0 and os.path.exists(docx_file):
                doc = Document(docx_file)
                body = doc.element.body
                omath = body.find(f'{{{ns_m}}}oMath')
                if omath is not None:
                    # Deep copy the element
                    result = etree.fromstring(etree.tostring(omath))
    except Exception as e:
        print(f'  Ошибка pandoc для "{latex_formula[:50]}": {e}')

    _MATH_CACHE[key] = result
    return result


def add_omath_to_paragraph(paragraph, omath_element):
    """Встраивает OMML-элемент в конец параграфа."""
    # Создаём run, в который помещаем math
    run_elem = OxmlElement('w:r')
    # Добавляем m:oMath как дочерний элемент run
    run_elem.append(omath_element)
    paragraph._p.append(run_elem)


def add_omath_paragraph(doc, omath_element, centered=True):
    """Создаёт отдельный параграф с display math."""
    p = doc.add_paragraph()
    p.paragraph_format.first_line_indent = Mm(0)
    p.paragraph_format.line_spacing = 1.5
    if centered:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run_elem = OxmlElement('w:r')
    run_elem.append(omath_element)
    p._p.append(run_elem)
    return p


# ---------------------------------------------------------------------------
# Inline formatting parser
# ---------------------------------------------------------------------------

def parse_inline_segments(text):
    """
    Разбивает строку на кортежи (type, content, [url]).
    """
    segments = []
    patterns = [
        ('math_block', r'\$\$(.+?)\$\$'),
        ('math',       r'\$(.+?)\$'),
        ('code',       r'`(.+?)`'),
        ('bold',       r'\*\*(.+?)\*\*'),
        ('italic',     r'\*(.+?)\*'),
        ('link',       r'\[(.+?)\]\((.+?)\)'),
    ]

    pos = 0
    while pos < len(text):
        best_match = None
        best_type = None
        for ptype, pat in patterns:
            m = re.match(pat, text[pos:])
            if m:
                best_match = m
                best_type = ptype
                break
        if best_match:
            if best_match.start() > 0:
                segments.append(('normal', text[pos:pos + best_match.start()]))
            if best_type == 'link':
                segments.append(('link', best_match.group(1), best_match.group(2)))
            else:
                segments.append((best_type, best_match.group(1)))
            pos += best_match.end()
        else:
            next_special = len(text)
            for pat_start in [r'\$\$', r'\$', r'`', r'\*\*', r'\*', r'\[']:
                m = re.search(pat_start, text[pos:])
                if m and m.start() < next_special:
                    next_special = m.start()
            if next_special > 0:
                segments.append(('normal', text[pos:pos + next_special]))
                pos += next_special
            else:
                segments.append(('normal', text[pos:]))
                pos = len(text)

    return segments


def add_rich_paragraph(doc, text, font_size=None, first_indent=True):
    """Добавляет параграф с rich formatting (включая рендеринг формул)."""
    segments = parse_inline_segments(text)
    if not segments:
        return None

    p = doc.add_paragraph()
    pf = p.paragraph_format
    pf.line_spacing = 1.5
    pf.first_line_indent = Mm(1.25) if first_indent else Mm(0)

    for seg in segments:
        stype = seg[0]

        if stype == 'normal':
            r = p.add_run(seg[1])
            r.font.name = 'Times New Roman'
            r.font.size = Pt(font_size or 14)

        elif stype == 'bold':
            r = p.add_run(seg[1])
            r.font.bold = True
            r.font.name = 'Times New Roman'
            r.font.size = Pt(font_size or 14)

        elif stype == 'italic':
            r = p.add_run(seg[1])
            r.font.italic = True
            r.font.name = 'Times New Roman'
            r.font.size = Pt(font_size or 14)

        elif stype == 'code':
            r = p.add_run(seg[1])
            r.font.name = 'Courier New'
            r.font.size = Pt(font_size or 11)

        elif stype == 'math':
            omath = latex_to_omml(seg[1], is_display=False)
            if omath is not None:
                # Встраиваем OMML как run
                run_elem = OxmlElement('w:r')
                run_elem.append(omath)
                p._p.append(run_elem)
            else:
                # fallback — моноширинный текст
                r = p.add_run(seg[1])
                r.font.name = 'Courier New'
                r.font.size = Pt(font_size or 11)

        elif stype == 'math_block':
            # Внутри абзаца $$...$$ — создаём display math
            omath = latex_to_omml(seg[1], is_display=True)
            if omath is not None:
                run_elem = OxmlElement('w:r')
                run_elem.append(omath)
                p._p.append(run_elem)
            else:
                r = p.add_run(seg[1])
                r.font.name = 'Courier New'
                r.font.size = Pt(font_size or 11)

        elif stype == 'link':
            r = p.add_run(seg[1])
            r.font.name = 'Times New Roman'
            r.font.size = Pt(font_size or 14)
            r.font.color.rgb = RGBColor(0, 0, 255)
            r.underline = True

    return p


# ---------------------------------------------------------------------------
# Main processor
# ---------------------------------------------------------------------------

def process_md_to_docx(input_path, output_path, base_dir):
    print(f'  Чтение: {input_path}')

    with open(input_path, 'r', encoding='utf-8') as f:
        content = f.read()

    doc = setup_document()
    lines = content.split('\n')

    i = 0
    figure_counter = 0
    in_mermaid = False
    mermaid_code = []
    in_math_block = False
    math_block_lines = []

    while i < len(lines):
        line = lines[i]

        # ----- Mermaid block -----
        if line.strip().startswith('```mermaid'):
            in_mermaid = True
            mermaid_code = []
            i += 1
            continue

        if in_mermaid and line.strip().startswith('```'):
            in_mermaid = False
            figure_counter += 1
            code = '\n'.join(mermaid_code)
            img_path = os.path.join(tempfile.gettempdir(), f'mermaid_{figure_counter}.png')
            print(f'  Mermaid {figure_counter}: рендеринг...')
            if render_mermaid(code, img_path):
                p = doc.add_paragraph()
                p.alignment = WD_ALIGN_PARAGRAPH.CENTER
                p.paragraph_format.first_line_indent = Mm(0)
                r = p.add_run()
                r.add_picture(img_path, width=Mm(140))
            else:
                p = doc.add_paragraph()
                r = p.add_run('[Диаграмма]')
                r.font.italic = True
            i += 1
            continue

        if in_mermaid:
            mermaid_code.append(line)
            i += 1
            continue

        # ----- Standalone display math $$...$$ (multi-line) -----
        if line.strip() == '$$':
            if not in_math_block:
                in_math_block = True
                math_block_lines = []
                i += 1
                continue
            else:
                in_math_block = False
                formula = '\n'.join(math_block_lines)
                if formula.strip():
                    omath = latex_to_omml(formula.strip(), is_display=True)
                    if omath is not None:
                        add_omath_paragraph(doc, omath, centered=True)
                    else:
                        p = doc.add_paragraph()
                        pf = p.paragraph_format
                        pf.first_line_indent = Mm(0)
                        pf.line_spacing = 1.5
                        r = p.add_run(formula.strip())
                        r.font.name = 'Courier New'
                        r.font.size = Pt(11)
                i += 1
                continue

        if in_math_block:
            math_block_lines.append(line)
            i += 1
            continue

        # ----- Regular code block ```...``` (non-mermaid) -----
        if line.strip().startswith('```'):
            code_lines = []
            i += 1
            while i < len(lines) and not lines[i].strip().startswith('```'):
                code_lines.append(lines[i])
                i += 1
            i += 1
            code_text = '\n'.join(code_lines)
            if code_text.strip():
                p = doc.add_paragraph()
                p.paragraph_format.first_line_indent = Mm(0)
                p.paragraph_format.line_spacing = 1.0
                r = p.add_run(code_text)
                r.font.name = 'Courier New'
                r.font.size = Pt(10)
            continue

        # ----- Image -----
        img_match = re.match(r'!\[.*?\]\(([^)]+\.png)\)', line.strip())
        if img_match:
            p = doc.add_paragraph()
            p.alignment = WD_ALIGN_PARAGRAPH.CENTER
            p.paragraph_format.first_line_indent = Mm(0)
            img_rel_path = img_match.group(1)
            img_abs_path = os.path.join(base_dir, img_rel_path)
            if os.path.exists(img_abs_path):
                r = p.add_run()
                r.add_picture(img_abs_path, width=Mm(150))
            else:
                r = p.add_run(f'[Изображение: {img_rel_path}]')
                r.font.italic = True
            i += 1
            continue

        # ----- Heading -----
        if line.strip().startswith('#'):
            level = len(re.match(r'^#+', line).group(0))
            heading_text = re.sub(r'^#+\s*', '', line).strip()
            doc.add_heading('', level=min(level, 3))
            p = doc.paragraphs[-1]
            p.clear()
            segments = parse_inline_segments(heading_text)
            for seg in segments:
                stype = seg[0]
                if stype == 'normal':
                    r = p.add_run(seg[1])
                    r.font.name = 'Times New Roman'
                    r.font.size = Pt(14)
                elif stype == 'bold':
                    r = p.add_run(seg[1])
                    r.font.bold = True
                    r.font.name = 'Times New Roman'
                    r.font.size = Pt(14)
                elif stype == 'italic':
                    r = p.add_run(seg[1])
                    r.font.italic = True
                    r.font.name = 'Times New Roman'
                    r.font.size = Pt(14)
                elif stype == 'code':
                    r = p.add_run(seg[1])
                    r.font.name = 'Courier New'
                    r.font.size = Pt(12)
                elif stype in ('math', 'math_block'):
                    omath = latex_to_omml(seg[1], is_display=(stype == 'math_block'))
                    if omath is not None:
                        run_elem = OxmlElement('w:r')
                        run_elem.append(omath)
                        p._p.append(run_elem)
                    else:
                        r = p.add_run(seg[1])
                        r.font.name = 'Courier New'
                        r.font.size = Pt(12)
            i += 1
            continue

        # ----- Table -----
        if (line.strip().startswith('|') and i + 1 < len(lines)
                and re.match(r'^\|[-| ]+\|$', lines[i + 1].strip())):
            table_lines = []
            while i < len(lines) and lines[i].strip().startswith('|'):
                table_lines.append(lines[i])
                i += 1
            if len(table_lines) >= 2:
                headers = [c.strip() for c in table_lines[0].split('|') if c.strip()]
                rows = []
                for tl in table_lines[2:]:
                    row = [c.strip() for c in tl.split('|') if c.strip()]
                    if row:
                        rows.append(row)
                caption = None
                if i < len(lines) and lines[i].strip().startswith('Таблица'):
                    caption = lines[i].strip()
                    i += 1
                add_table(doc, headers, rows, caption)
            continue

        # ----- List item -----
        list_match = re.match(r'^(\s*)[-*]\s+(.+)', line)
        if list_match:
            indent_level = len(list_match.group(1)) // 2
            text = list_match.group(2)
            p = add_rich_paragraph(doc, text, first_indent=False)
            if p:
                p.paragraph_format.left_indent = Mm(10 + indent_level * 10)
                p.paragraph_format.first_line_indent = Mm(0)
                # Добавляем bullet в начало
                bullet_run = OxmlElement('w:r')
                bullet_run.text = '• '
                p._p.insert(0, bullet_run)
            i += 1
            continue

        num_list_match = re.match(r'^(\s*)(\d+)\.\s+(.+)', line)
        if num_list_match:
            indent_level = len(num_list_match.group(1)) // 2
            num = num_list_match.group(2)
            text = num_list_match.group(3)
            p = add_rich_paragraph(doc, text, first_indent=False)
            if p:
                p.paragraph_format.left_indent = Mm(10 + indent_level * 10)
                p.paragraph_format.first_line_indent = Mm(0)
                num_run = OxmlElement('w:r')
                num_run.text = f'{num}. '
                p._p.insert(0, num_run)
            i += 1
            continue

        # ----- Regular paragraph -----
        if line.strip():
            add_rich_paragraph(doc, line.strip())
        else:
            doc.add_paragraph()

        i += 1

    doc.save(output_path)
    print(f'  Сохранён: {output_path}')


def main():
    base_dir = Path(__file__).parent
    files = [
        ('math-test.md', 'math-test.docx'),
    ]
    for md_name, docx_name in files:
        md_path = base_dir / md_name
        docx_path = base_dir / docx_name
        if md_path.exists():
            print(f'Обработка: {md_name}')
            process_md_to_docx(str(md_path), str(docx_path), base_dir)
        else:
            print(f'Не найден: {md_path}')


if __name__ == '__main__':
    main()
