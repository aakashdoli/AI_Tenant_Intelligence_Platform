import re
import structlog
from pathlib import Path

log = structlog.get_logger(__name__)


class TextExtractor:
    """Extracts raw text from PDF, DOCX, and TXT files."""

    def extract(self, file_path: str, mime_type: str) -> str:
        path = Path(file_path)
        if not path.exists():
            raise FileNotFoundError(f"File not found: {file_path}")

        if mime_type == "application/pdf":
            return self._extract_pdf(str(path))
        elif mime_type == "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
            return self._extract_docx(str(path))
        elif mime_type == "text/plain":
            return self._extract_txt(str(path))
        else:
            raise ValueError(f"Unsupported MIME type: {mime_type}")

    def _extract_pdf(self, path: str) -> str:
        import pdfplumber

        texts = []
        with pdfplumber.open(path) as pdf:
            for page in pdf.pages:
                text = page.extract_text()
                if text:
                    texts.append(text)

        raw = "\n\n".join(texts)
        return self._clean(raw)

    def _extract_docx(self, path: str) -> str:
        from docx import Document

        doc = Document(path)
        paragraphs = [p.text for p in doc.paragraphs if p.text.strip()]
        raw = "\n\n".join(paragraphs)
        return self._clean(raw)

    def _extract_txt(self, path: str) -> str:
        with open(path, "r", encoding="utf-8", errors="replace") as f:
            raw = f.read()
        return self._clean(raw)

    @staticmethod
    def _clean(text: str) -> str:
        # Normalize whitespace and remove non-printable characters
        text = re.sub(r"[^\x09\x0A\x0D\x20-\x7E -￿]", " ", text)
        text = re.sub(r"\n{3,}", "\n\n", text)
        text = re.sub(r"[ \t]{2,}", " ", text)
        return text.strip()
