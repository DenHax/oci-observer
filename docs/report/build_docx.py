#!/usr/bin/env python3
"""
Скрипт для конвертации markdown файлов в docx с форматированием по ГОСТ.
Включает рендеринг mermaid диаграмм.
"""

import os
import re
import subprocess
import tempfile
from pathlib import Path

from docx import Document
from docx.shared import Pt, Mm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml.ns import qn


def setup_document():
    """Создание документа с настройками по ГОСТ."""
    doc = Document()

    section = doc.sections[0]
    section.page_width = Mm(210)
    section.page_height = Mm(297)
    section.left_margin = Mm(25)
    section.right_margin = Mm(20)
    section.top_margin = Mm(20)
    section.bottom_margin = Mm(20)

    # Настройка стиля Normal
    style = doc.styles['Normal']
    font = style.font
    font.name = 'Times New Roman'
    font.size = Pt(14)
    font.color.rgb = RGBColor(0, 0, 0)

    paragraph_format = style.paragraph_format
    paragraph_format.line_spacing = 1.5
    paragraph_format.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    paragraph_format.first_line_indent = Mm(1.25)

    # Настройка стилей заголовков -强制使用 Times New Roman
    for level in range(1, 4):
        heading_style = doc.styles[f'Heading {level}']

        # Сначала устанавливаем шрифт через XML
        rpr = heading_style.element.get_or_add_rPr()
        rFonts = rpr.find(qn('w:rFonts'))
        if rFonts is None:
            rFonts = heading_style.element.makeelement(qn('w:rFonts'), {})
            rpr.insert(0, rFonts)
        rFonts.set(qn('w:ascii'), 'Times New Roman')
        rFonts.set(qn('w:hAnsi'), 'Times New Roman')
        rFonts.set(qn('w:cs'), 'Times New Roman')

        # Теперь через Python API
        heading_font = heading_style.font
        heading_font.name = 'Times New Roman'
        heading_font.size = Pt(14)
        heading_font.bold = True
        heading_font.color.rgb = RGBColor(0, 0, 0)

        heading_paragraph_format = heading_style.paragraph_format
        heading_paragraph_format.line_spacing = 1.5
        heading_paragraph_format.alignment = WD_ALIGN_PARAGRAPH.LEFT
        heading_paragraph_format.first_line_indent = Mm(1.25)
        heading_paragraph_format.space_before = Pt(12)
        heading_paragraph_format.space_after = Pt(6)

    return doc


def render_mermaid(mermaid_code: str, output_path: str, width=800, height=600) -> bool:
    """Рендеринг mermaid диаграммы."""
    with tempfile.NamedTemporaryFile(mode='w', suffix='.mmd', delete=False, encoding='utf-8') as f:
        f.write(mermaid_code)
        temp_file = f.name

    try:
        result = subprocess.run(
            ['mmdc', '-i', temp_file, '-o', output_path, '-w', str(width), '-H', str(height), '-b', 'white'],
            capture_output=True,
            text=True,
            timeout=60
        )
        return os.path.exists(output_path)
    except (subprocess.TimeoutExpired, Exception) as e:
        print(f'  Ошибка рендеринга: {e}')
        return False
    finally:
        if os.path.exists(temp_file):
            os.unlink(temp_file)


def add_table(doc: Document, headers: list, rows: list, caption: str = None):
    """Добавление таблицы."""
    if caption:
        p = doc.add_paragraph()
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        p.paragraph_format.first_line_indent = Mm(0)
        run = p.add_run(caption)
        run.font.size = Pt(12)
        run.font.bold = True
        run.font.name = 'Times New Roman'

    table = doc.add_table(rows=1 + len(rows), cols=max(len(headers), 1))
    table.style = 'Table Grid'

    for i, header in enumerate(headers):
        if i < len(table.rows[0].cells):
            cell = table.rows[0].cells[i]
            cell.text = header
            for p in cell.paragraphs:
                p.alignment = WD_ALIGN_PARAGRAPH.CENTER
                for r in p.runs:
                    r.font.bold = True
                    r.font.size = Pt(12)
                    r.font.name = 'Times New Roman'

    for row_idx, row_data in enumerate(rows):
        for col_idx, cell_text in enumerate(row_data):
            if col_idx < len(table.rows[row_idx + 1].cells):
                cell = table.rows[row_idx + 1].cells[col_idx]
                cell.text = str(cell_text)
                for p in cell.paragraphs:
                    for r in p.runs:
                        r.font.size = Pt(12)
                        r.font.name = 'Times New Roman'

    doc.add_paragraph()


def process_file(input_path: str, output_path: str):
    """Обработка одного markdown файла."""
    print(f'Обработка: {input_path}')

    with open(input_path, 'r', encoding='utf-8') as f:
        content = f.read()

    doc = setup_document()
    lines = content.split('\n')
    i = 0
    diagram_counter = 0
    table_counter = 0

    while i < len(lines):
        line = lines[i]

        # Mermaid блок
        if line.strip().startswith('```mermaid'):
            diagram_counter += 1
            mermaid_lines = []
            i += 1
            while i < len(lines) and not lines[i].strip().startswith('```'):
                mermaid_lines.append(lines[i])
                i += 1

            mermaid_code = '\n'.join(mermaid_lines)
            print(f'  Диаграмма {diagram_counter}: рендеринг...')

            img_path = os.path.join(tempfile.gettempdir(), f'diagram_{diagram_counter}.png')
            if render_mermaid(mermaid_code, img_path):
                p = doc.add_paragraph()
                p.alignment = WD_ALIGN_PARAGRAPH.CENTER
                p.paragraph_format.first_line_indent = Mm(0)
                run = p.add_run()
                run.add_picture(img_path, width=Mm(140))
                print(f'  Диаграмма {diagram_counter}: OK')
            else:
                p = doc.add_paragraph()
                p.alignment = WD_ALIGN_PARAGRAPH.CENTER
                run = p.add_run(f'[Диаграмма {diagram_counter}]')
                run.font.italic = True
                print(f'  Диаграмма {diagram_counter}: ошибка рендеринга')

            i += 1
            continue

        # Пропуск mermaid блоков (уже обработаны)
        if line.strip().startswith('```'):
            i += 1
            continue

        # Заголовок
        if line.strip().startswith('#'):
            level = len(line.split('#')[0]) // 1
            heading_text = line.strip('#').strip()
            doc.add_heading(heading_text, level=min(level, 3))
            i += 1
            continue

        # Таблица
        if line.strip().startswith('|') and i + 1 < len(lines) and '|' in lines[i + 1]:
            table_lines = []
            while i < len(lines) and lines[i].strip().startswith('|'):
                table_lines.append(lines[i])
                i += 1

            if len(table_lines) >= 2:
                headers = [c.strip() for c in table_lines[0].split('|') if c.strip()]

                rows = []
                for tl in table_lines[1:]:
                    if '---' in tl:
                        continue
                    row = [c.strip() for c in tl.split('|') if c.strip()]
                    if row:
                        rows.append(row)

                caption = None
                while i < len(lines) and lines[i].strip():
                    if lines[i].strip().startswith('Таблица'):
                        caption = lines[i].strip()
                        i += 1
                        break
                    elif lines[i].strip().startswith('#') or lines[i].strip().startswith('|') or lines[i].strip().startswith('```'):
                        break
                    i += 1

                table_counter += 1
                if not caption:
                    caption = f'Таблица {table_counter}'

                add_table(doc, headers, rows, caption)
            continue

        # Обычный текст
        if line.strip():
            p = doc.add_paragraph()
            p.add_run(line.strip())

        i += 1

    doc.save(output_path)
    print(f'Сохранен: {output_path}\n')


def main():
    base_dir = Path(__file__).parent
    output_dir = base_dir / 'output'
    output_dir.mkdir(exist_ok=True)

    files = [
        ('output_package.md', 'output_package.docx'),
        ('output_flow.md', 'output_flow.docx'),
        ('output_deploy_test.md', 'output_deploy_test.docx'),
        ('output_user_guide.md', 'output_user_guide.docx'),
        ('output_operator_messages.md', 'output_operator_messages.docx'),
    ]

    for md_file, docx_file in files:
        input_path = base_dir / 'output' / md_file
        output_path = output_dir / docx_file
        if input_path.exists():
            process_file(str(input_path), str(output_path))
        else:
            print(f'Не найден: {input_path}')


if __name__ == '__main__':
    main()
