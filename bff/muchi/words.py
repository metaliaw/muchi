"""What MUCHI says to a person, read from catalogs outside the code.

Each locale has one YAML file in `constants/`. The code names a key and
its slots; the catalog holds the words. The locale of the current request
lives in a context variable, so nothing below the entry point carries it.
"""
from __future__ import annotations

from contextvars import ContextVar
from functools import lru_cache

import yaml

from muchi.paths import ROOT

LOCALES = ("es", "en")
DEFAULT_LOCALE = "es"
WORDS_DIR = ROOT / "constants"

_locale: ContextVar[str] = ContextVar("muchi_locale", default=DEFAULT_LOCALE)


def read_locale(header: str | None) -> str:
    """The first supported language in an Accept-Language header."""
    for part in (header or "").split(","):
        tag = part.split(";")[0].strip().lower()
        if tag[:2] in LOCALES:
            return tag[:2]
    return DEFAULT_LOCALE


def set_locale(locale: str):
    """Sets the locale for this context and returns the token that undoes it."""
    return _locale.set(locale if locale in LOCALES else DEFAULT_LOCALE)


def reset_locale(token) -> None:
    _locale.reset(token)


def current_locale() -> str:
    return _locale.get()


@lru_cache(maxsize=None)
def read_words(locale: str) -> dict[str, str]:
    """Reads one catalog once. Every value must be non-empty text."""
    doc = yaml.safe_load((WORDS_DIR / f"words.{locale}.yaml").read_text(encoding="utf-8"))
    if not isinstance(doc, dict) or not all(
            isinstance(key, str) and isinstance(text, str) and text.strip()
            for key, text in doc.items()):
        raise ValueError(f"words.{locale}.yaml must map keys to non-empty text")
    return doc


def say(key: str, **slots) -> str:
    """The text for a key in the current locale, with its slots filled.

    A `count` slot picks `key.one` or `key.other` when the bare key is absent.
    A key missing from the locale falls back to the default one.
    """
    for locale in (current_locale(), DEFAULT_LOCALE):
        words = read_words(locale)
        named = key
        if named not in words and "count" in slots:
            named = f"{key}.one" if slots["count"] == 1 else f"{key}.other"
        if named in words:
            return words[named].format(**slots)
    raise KeyError(key)
