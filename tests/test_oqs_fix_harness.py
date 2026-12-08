"""
Regression tests for community-reported issue #34.

test_oqs_fix.py used to print a failed Dilithium verification result and still
finish with "ALL TESTS PASSED!" and a zero exit status. These tests pin the
harness contract:

- every failed check, including a false verification verdict, must make the
  script report failure and exit non-zero;
- the success banner must only appear when every check passed;
- a missing OQS backend is reported honestly instead of as a success.

Run with: pytest tests/test_oqs_fix_harness.py -v
"""

import hashlib
import secrets
import subprocess
import sys
import types
from pathlib import Path

import pytest

import test_oqs_fix

REPO_ROOT = Path(__file__).resolve().parents[1]

MOCK_SIGNATURE_SIZE = 3293


def _fake_oqs_module(accept_everything=False):
    """Build a fake `oqs` module whose Dilithium semantics are honest by default.

    When accept_everything is True the backend mirrors the bug class reported in
    issue #34: it claims every signature is valid.
    """
    module = types.ModuleType("oqs")

    class FakeSignature:
        def __init__(self, algorithm):
            self.algorithm = algorithm
            self._public_key = None

        def generate_keypair(self):
            self._public_key = secrets.token_bytes(48)
            return self._public_key

        def export_secret_key(self):
            return secrets.token_bytes(64)

        def sign(self, message):
            core = hashlib.sha256(self._public_key + message).digest()
            return (core * (MOCK_SIGNATURE_SIZE // len(core) + 1))[:MOCK_SIGNATURE_SIZE]

        def verify(self, message, signature, public_key):
            if accept_everything:
                return True
            core = hashlib.sha256(public_key + message).digest()
            expected = (core * (MOCK_SIGNATURE_SIZE // len(core) + 1))[:MOCK_SIGNATURE_SIZE]
            return signature == expected

        def __enter__(self):
            return self

        def __exit__(self, *exc_info):
            return False

    class FakeKeyEncapsulation:
        def __init__(self, algorithm):
            self.algorithm = algorithm

        def generate_keypair(self):
            return secrets.token_bytes(32)

        def export_secret_key(self):
            return secrets.token_bytes(64)

        def __enter__(self):
            return self

        def __exit__(self, *exc_info):
            return False

    module.Signature = FakeSignature
    module.KeyEncapsulation = FakeKeyEncapsulation
    return module


def test_harness_accepts_honest_backend(monkeypatch):
    monkeypatch.setitem(sys.modules, "oqs", _fake_oqs_module(accept_everything=False))
    assert test_oqs_fix.test_oqs_import() is True


def test_harness_rejects_backend_that_accepts_invalid_signatures(monkeypatch):
    monkeypatch.setitem(sys.modules, "oqs", _fake_oqs_module(accept_everything=True))
    assert test_oqs_fix.test_oqs_import() is False


def test_failed_verification_returns_nonzero_and_no_success_banner(monkeypatch, capsys):
    monkeypatch.setitem(sys.modules, "oqs", _fake_oqs_module(accept_everything=True))

    assert test_oqs_fix.main() == 1

    captured = capsys.readouterr()
    assert "ALL TESTS PASSED" not in captured.out
    assert "[ERROR]" in captured.out


def test_all_tests_pass_returns_zero_and_truthful_summary(monkeypatch, capsys):
    monkeypatch.setitem(sys.modules, "oqs", _fake_oqs_module(accept_everything=False))

    assert test_oqs_fix.main() == 0

    captured = capsys.readouterr()
    assert "ALL TESTS PASSED" in captured.out


def test_missing_backend_reports_failure_not_success(monkeypatch, capsys):
    monkeypatch.setitem(sys.modules, "oqs", None)

    assert test_oqs_fix.test_oqs_import() is False
    assert test_oqs_fix.main() == 1

    captured = capsys.readouterr()
    assert "ALL TESTS PASSED" not in captured.out
    assert "pip install python-oqs" in captured.out


def test_script_exit_code_matches_reported_result():
    proc = subprocess.run(
        [sys.executable, "test_oqs_fix.py"],
        cwd=str(REPO_ROOT),
        capture_output=True,
        text=True,
        timeout=300,
    )

    if proc.returncode == 0:
        assert "ALL TESTS PASSED" in proc.stdout
    else:
        assert "ALL TESTS PASSED" not in proc.stdout
