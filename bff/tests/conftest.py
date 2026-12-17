"""Fixtures compartidas para aislar cubetas de spike arrest entre pruebas."""
import pytest

from server.spike_arrest import default_spike_arrest


@pytest.fixture(autouse=True)
def reset_bff_spike_arrest():
    default_spike_arrest.reset()
    yield
    default_spike_arrest.reset()
