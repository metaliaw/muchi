"""Los catálogos de palabras: mismas claves, mismas ranuras, un idioma por pedido."""
import re
import string

import pytest
from fastapi.testclient import TestClient

from muchi import words
from muchi.mtg import phrases


def read_slots(text: str) -> set[str]:
    return {name for _, name, _, _ in string.Formatter().parse(text) if name}


def test_every_locale_declares_the_same_keys():
    expected = set(words.read_words(words.DEFAULT_LOCALE))
    for locale in words.LOCALES:
        assert set(words.read_words(locale)) == expected, locale


def test_every_locale_fills_the_same_slots():
    base = words.read_words(words.DEFAULT_LOCALE)
    for locale in words.LOCALES:
        for key, text in words.read_words(locale).items():
            assert read_slots(text) == read_slots(base[key]), (locale, key)


def test_say_follows_the_locale_and_the_count():
    assert words.say("stock.units", count=1) == "1 unidad"
    token = words.set_locale("en")
    try:
        assert words.say("stock.units", count=1) == "1 unit"
        assert words.say("stock.units", count=3) == "3 units"
    finally:
        words.reset_locale(token)
    assert words.say("stock.units", count=3) == "3 unidades"


def test_say_refuses_a_key_no_catalog_has():
    with pytest.raises(KeyError):
        words.say("no.such.key")


@pytest.mark.parametrize("header, expected", [
    ("en", "en"), ("en-US,en;q=0.9,es;q=0.8", "en"), ("es-CL", "es"),
    ("fr-FR,en;q=0.5", "en"), ("fr", "es"), ("", "es"), (None, "es"),
])
def test_read_locale_takes_the_first_supported_language(header, expected):
    assert words.read_locale(header) == expected


def test_an_unknown_locale_falls_back_to_the_default():
    token = words.set_locale("fr")
    try:
        assert words.current_locale() == words.DEFAULT_LOCALE
    finally:
        words.reset_locale(token)


def test_every_locale_has_a_phrase_book_of_the_same_shape():
    base = phrases.read_phrases(phrases.path_for(words.DEFAULT_LOCALE))
    for locale in words.LOCALES:
        book = phrases.read_phrases(phrases.path_for(locale))
        assert book.every == base.every
        assert set(book.fault) == set(base.fault)
        assert len(book.help_topics) == len(base.help_topics)


def test_the_request_header_chooses_the_language():
    from server import main
    client = TestClient(main.app)
    spanish = client.get("/api/muchi").json()
    english = client.get("/api/muchi", headers={"Accept-Language": "en"}).json()
    assert spanish["greetings"] != english["greetings"]
    missing = client.get("/api/card", params={"name": ""}, headers={"Accept-Language": "en"})
    assert missing.status_code == 422
    assert words.current_locale() == words.DEFAULT_LOCALE


def test_slots_survive_translation_in_fault_phrases():
    for locale in words.LOCALES:
        book = phrases.read_phrases(phrases.path_for(locale))
        for family in book.fault.values():
            for phrase in family:
                assert set(re.findall(r"\{(\w+)\}", phrase.text)) <= {"detalle", "codigo"}
