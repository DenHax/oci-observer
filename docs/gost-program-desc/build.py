#!/usr/bin/env python3
"""
Скрипт конвертации .md файла описания программы в .docx с форматированием по ГОСТ.
Основан на docs/diplome/build.py.
Поддерживает: таблицы, заголовки, PNG изображения (диаграммы).
СИМВОЛЫ ` и ** НЕ КОНВЕРТИРУЮТСЯ -- остаются как текст в документе.
"""

import os
import re
from pathlib import Path

from docx import Document
from docx.shared import Pt, Mm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH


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


def add_table(doc, headers, rows, caption=None):
    """Добавление таблицы с подписью."""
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
        for p in cell.paragraphs:
            p.alignment = WD_ALIGN_PARAGRAPH.CENTER
            for r in p.runs:
                r.font.bold = True
                r.font.size = Pt(11)
                r.font.name = 'Times New Roman'

    for ri, row_data in enumerate(rows):
        for ci, cell_text in enumerate(row_data):
            if ci < len(table.rows[ri + 1].cells):
                cell = table.rows[ri + 1].cells[ci]
                cell.text = str(cell_text)
                for p in cell.paragraphs:
                    for r in p.runs:
                        r.font.size = Pt(11)
                        r.font.name = 'Times New Roman'

    doc.add_paragraph()


def process_md_to_docx(input_path, output_path, base_dir):
    """Обработка .md файла и создание .docx."""
    print(f'  Чтение: {input_path}')

    with open(input_path, 'r', encoding='utf-8') as f:
        content = f.read()

    doc = setup_document()
    lines = content.split('\n')

    i = 0
    figure_counter = 0
    in_code_block = False

    while i < len(lines):
        line = lines[i]

        # Code block (фенси-блоки с ```)
        if line.strip().startswith('```'):
            in_code_block = not in_code_block
            if in_code_block:
                p = doc.add_paragraph()
                run = p.add_run(line)
                run.font.name = 'Times New Roman'
                run.font.size = Pt(12)
                p.paragraph_format.first_line_indent = Mm(0)
            else:
                p = doc.add_paragraph()
                run = p.add_run(line)
                run.font.name = 'Times New Roman'
                run.font.size = Pt(12)
                p.paragraph_format.first_line_indent = Mm(0)
            i += 1
            continue

        if in_code_block:
            p = doc.add_paragraph()
            run = p.add_run(line)
            run.font.name = 'Times New Roman'
            run.font.size = Pt(12)
            p.paragraph_format.first_line_indent = Mm(0)
            p.paragraph_format.left_indent = Mm(10)
            i += 1
            continue

        # Image reference: ![alt](path.png) or ![alt](path.svg)
        img_match = re.match(r'!\[.*?\]\(([^)]+\.(png|svg))\)', line.strip())
        if img_match:
            figure_counter += 1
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

        # Heading
        if line.strip().startswith('#'):
            level = len(re.match(r'^#+', line).group(0))
            heading_text = line.strip('# ').strip()
            doc.add_heading(heading_text, level=min(level, 3))
            i += 1
            continue

        # Table: starts with | and next line has |---
        if (line.strip().startswith('|') and i + 1 < len(lines)
                and re.match(r'^\|[-| ]+\|$', lines[i + 1].strip())):
            table_lines = []
            while i < len(lines) and lines[i].strip().startswith('|'):
                table_lines.append(lines[i])
                i += 1

            if len(table_lines) >= 2:
                headers = [c.strip() for c in table_lines[0].split('|')
                           if c.strip()]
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

        # Regular text
        if line.strip():
            p = doc.add_paragraph()
            p.add_run(line.strip())

        i += 1

    doc.save(output_path)
    print(f'  Сохранён: {output_path}')


def main():
    base_dir = Path(__file__).parent

    md_path = base_dir / 'program-desc.md'
    docx_path = base_dir / 'program-desc.docx'

    if md_path.exists():
        print(f'Обработка: program-desc.md')
        process_md_to_docx(str(md_path), str(docx_path), base_dir)
    else:
        print(f'Не найден: {md_path}')


if __name__ == '__main__':
    main()
