#!/usr/bin/env python3
"""docx 文本提取：段落 + 表格行。被 Go 后端通过 os/exec 调用。

优先 python-docx；失败则宽松解析 XML（zip + lxml recover）。
输出：每行一个段落，stdout 打印。
"""
import sys

W_NS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"


def extract_with_python_docx(path):
    import docx
    d = docx.Document(path)
    paras = [p.text for p in d.paragraphs]
    for table in d.tables:
        for row in table.rows:
            paras.append(" | ".join(c.text.strip() for c in row.cells))
    return [p for p in paras if p.strip()]


def extract_recover(path):
    import zipfile
    from lxml import etree
    paras = []
    with zipfile.ZipFile(path) as z:
        names = [n for n in z.namelist()
                 if n == "word/document.xml"
                 or n.startswith("word/header") or n.startswith("word/footer")]
        for name in names:
            try:
                parser = etree.XMLParser(recover=True, resolve_entities=False, huge_tree=True)
                root = etree.fromstring(z.read(name), parser)
            except Exception:
                continue
            for p in root.iter("{%s}p" % W_NS):
                buf = []
                for node in p.iter():
                    tag = etree.QName(node).localname
                    if tag == "t" and node.text:
                        buf.append(node.text)
                    elif tag == "tab":
                        buf.append("\t")
                    elif tag in ("br", "cr"):
                        buf.append("\n")
                text = "".join(buf).strip()
                if text:
                    paras.append(text)
    return paras


def main():
    path = sys.argv[1]
    try:
        paras = extract_with_python_docx(path)
    except Exception:
        paras = extract_recover(path)
    for p in paras:
        print(p)


if __name__ == "__main__":
    main()