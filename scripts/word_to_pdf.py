#!/usr/bin/env python3
"""Word → PDF 转换（Word COM）。被 Go 后端通过 os/exec 调用。

优先 docx2pdf，其次 win32com.client。成功则输出 PDF 到指定路径。
"""
import sys


def main():
    doc_path, out_path = sys.argv[1], sys.argv[2]
    # ① docx2pdf
    try:
        from docx2pdf import convert
        convert(doc_path, out_path)
        import os
        if os.path.exists(out_path):
            return 0
    except Exception:
        pass
    # ② win32com
    try:
        import win32com.client
        word = win32com.client.DispatchEx("Word.Application")
        word.Visible = False
        try:
            word.Documents.Open(doc_path, ReadOnly=True).SaveAs2(out_path, FileFormat=17)
            import os
            if os.path.exists(out_path):
                return 0
        finally:
            word.Quit()
    except Exception:
        pass
    return 1


if __name__ == "__main__":
    sys.exit(main())