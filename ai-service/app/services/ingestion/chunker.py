from dataclasses import dataclass, field
from typing import List

from app.core.config import settings


@dataclass
class Chunk:
    text: str
    index: int
    char_start: int
    char_end: int
    metadata: dict = field(default_factory=dict)


class TextChunker:
    """
    Sliding-window chunker with configurable size and overlap.
    Splits on sentence boundaries where possible to preserve coherence.
    """

    def __init__(
        self,
        chunk_size: int = settings.chunk_size,
        chunk_overlap: int = settings.chunk_overlap,
    ):
        self.chunk_size = chunk_size
        self.chunk_overlap = chunk_overlap

    def chunk(self, text: str, base_metadata: dict | None = None) -> List[Chunk]:
        if not text.strip():
            return []

        sentences = self._split_sentences(text)
        chunks: List[Chunk] = []
        current_tokens: List[str] = []
        current_len = 0
        char_cursor = 0
        chunk_index = 0

        for sentence in sentences:
            sentence_words = sentence.split()
            sentence_len = len(sentence_words)

            if current_len + sentence_len > self.chunk_size and current_tokens:
                # Emit chunk
                chunk_text = " ".join(current_tokens)
                char_start = text.find(chunk_text, max(0, char_cursor - len(chunk_text) - 100))
                chunks.append(
                    Chunk(
                        text=chunk_text,
                        index=chunk_index,
                        char_start=max(0, char_start),
                        char_end=max(0, char_start) + len(chunk_text),
                        metadata={**(base_metadata or {}), "chunk_index": chunk_index},
                    )
                )
                chunk_index += 1

                # Slide window: retain overlap
                overlap_words = current_tokens[-self.chunk_overlap:] if self.chunk_overlap > 0 else []
                current_tokens = overlap_words + sentence_words
                current_len = len(current_tokens)
            else:
                current_tokens.extend(sentence_words)
                current_len += sentence_len

        # Final chunk
        if current_tokens:
            chunk_text = " ".join(current_tokens)
            chunks.append(
                Chunk(
                    text=chunk_text,
                    index=chunk_index,
                    char_start=len(text) - len(chunk_text),
                    char_end=len(text),
                    metadata={**(base_metadata or {}), "chunk_index": chunk_index},
                )
            )

        return chunks

    @staticmethod
    def _split_sentences(text: str) -> List[str]:
        import re
        # Split on sentence boundaries while preserving paragraphs
        sentences = re.split(r"(?<=[.!?])\s+|\n\n+", text)
        return [s.strip() for s in sentences if s.strip()]
