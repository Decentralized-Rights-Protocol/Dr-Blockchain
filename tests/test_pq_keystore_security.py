"""
Regression tests for community-reported issues #33 and #32.

Issue #33: A failed keystore unlock must never leave the manager in a state
where later key generation, rotation, or persistence overwrites the existing
encrypted keystore.

Issue #32: KeyRotationManager must use the authoritative key-lifetime
configuration on the contained PostQuantumKeyManager instead of an undefined
attribute.

Run with: pytest tests/test_pq_keystore_security.py -v
"""

import os
import time
from pathlib import Path

import pytest

from src.crypto.post_quantum.pq_keys import (
    DilithiumKeyPair,
    KeyRevocationManager,
    KeyRotationManager,
    KeystoreUnlockError,
    KyberKeyPair,
    PostQuantumCryptoError,
    PostQuantumKeyManager,
)

CORRECT_PASSWORD = "correct-horse-battery-staple"
WRONG_PASSWORD = "wrong-password"


@pytest.fixture
def keystore_dir(tmp_path):
    return tmp_path / "keystore"


def _read_keystore_bytes(keystore_dir):
    return (Path(keystore_dir) / "keys.enc").read_bytes()


def _make_populated_keystore(keystore_dir):
    km = PostQuantumKeyManager(
        keystore_path=keystore_dir, master_password=CORRECT_PASSWORD, key_lifetime_days=30
    )
    kyber = km.generate_kyber_keypair("Kyber512", expires_in_days=30)
    dilithium = km.generate_dilithium_keypair("Dilithium2", expires_in_days=30)
    return km, kyber, dilithium


class TestKeystoreUnlockSecurity:
    """Issue #33: failed unlocks must be explicit failures that preserve key material"""

    def test_correct_password_unlocks_existing_keystore(self, keystore_dir):
        _, kyber, dilithium = _make_populated_keystore(keystore_dir)

        reopened = PostQuantumKeyManager(
            keystore_path=keystore_dir, master_password=CORRECT_PASSWORD
        )

        assert reopened.get_kyber_keypair(kyber.key_id) is not None
        assert reopened.get_dilithium_keypair(dilithium.key_id) is not None
        assert len(reopened.list_kyber_keys()) == 1
        assert len(reopened.list_dilithium_keys()) == 1

    def test_wrong_password_fails_and_preserves_keystore(self, keystore_dir):
        _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        with pytest.raises(KeystoreUnlockError):
            PostQuantumKeyManager(keystore_path=keystore_dir, master_password=WRONG_PASSWORD)

        assert _read_keystore_bytes(keystore_dir) == original_bytes

    def test_corrupted_ciphertext_fails_safely(self, keystore_dir):
        _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        corrupted = bytearray(original_bytes)
        corrupted[40] ^= 0x01
        (keystore_dir / "keys.enc").write_bytes(bytes(corrupted))

        with pytest.raises(KeystoreUnlockError):
            PostQuantumKeyManager(keystore_path=keystore_dir, master_password=CORRECT_PASSWORD)

        assert _read_keystore_bytes(keystore_dir) == bytes(corrupted)
        assert not list(keystore_dir.glob("*.tmp"))

    def test_truncated_keystore_fails_safely(self, keystore_dir):
        _make_populated_keystore(keystore_dir)
        (keystore_dir / "keys.enc").write_bytes(b"\x00" * 10)

        with pytest.raises(KeystoreUnlockError):
            PostQuantumKeyManager(keystore_path=keystore_dir, master_password=CORRECT_PASSWORD)

        assert _read_keystore_bytes(keystore_dir) == b"\x00" * 10

    def test_key_generation_rejected_after_failed_unlock(self, keystore_dir):
        km, kyber, _ = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        corrupted = bytearray(original_bytes)
        corrupted[40] ^= 0x01
        (keystore_dir / "keys.enc").write_bytes(bytes(corrupted))

        with pytest.raises(KeystoreUnlockError):
            km._load_keys()
        assert km._keystore_unlocked is False

        with pytest.raises(KeystoreUnlockError):
            km.generate_kyber_keypair("Kyber512")
        with pytest.raises(KeystoreUnlockError):
            km.generate_dilithium_keypair("Dilithium2")
        with pytest.raises(KeystoreUnlockError):
            km.revoke_key(kyber.key_id)

        (keystore_dir / "keys.enc").write_bytes(original_bytes)
        km._load_keys()
        assert km._keystore_unlocked is True
        km.generate_kyber_keypair("Kyber512")

    def test_key_rotation_rejected_after_failed_unlock(self, keystore_dir):
        km, kyber, _ = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        corrupted = bytearray(original_bytes)
        corrupted[40] ^= 0x01
        (keystore_dir / "keys.enc").write_bytes(bytes(corrupted))

        with pytest.raises(KeystoreUnlockError):
            km._load_keys()

        rotation = KeyRotationManager(km)
        with pytest.raises(KeystoreUnlockError):
            rotation.rotate_key(kyber.key_id)

    def test_failed_unlock_never_destroys_existing_material(self, keystore_dir):
        km, kyber, dilithium = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        with pytest.raises(KeystoreUnlockError):
            PostQuantumKeyManager(keystore_path=keystore_dir, master_password=WRONG_PASSWORD)

        assert _read_keystore_bytes(keystore_dir) == original_bytes

        reopened = PostQuantumKeyManager(
            keystore_path=keystore_dir, master_password=CORRECT_PASSWORD
        )
        assert reopened.get_kyber_keypair(kyber.key_id) is not None
        assert reopened.get_dilithium_keypair(dilithium.key_id) is not None

    def test_missing_keystore_initializes_through_first_time_setup(self, keystore_dir):
        assert not keystore_dir.exists()

        km = PostQuantumKeyManager(keystore_path=keystore_dir, master_password=CORRECT_PASSWORD)
        assert km._keystore_unlocked is True

        kyber = km.generate_kyber_keypair("Kyber512", expires_in_days=30)
        assert (keystore_dir / "keys.enc").exists()
        assert km.get_kyber_keypair(kyber.key_id) is not None

        key_file = keystore_dir / "keys.enc"
        assert (key_file.stat().st_mode & 0o777) == 0o600
        assert (keystore_dir.stat().st_mode & 0o777) == 0o700

    def test_reset_keystore_is_the_explicit_destructive_path(self, keystore_dir):
        _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        with pytest.raises(KeystoreUnlockError):
            PostQuantumKeyManager(keystore_path=keystore_dir, master_password=WRONG_PASSWORD)
        assert _read_keystore_bytes(keystore_dir) == original_bytes

        replacement = PostQuantumKeyManager.reset_keystore(
            keystore_dir, master_password=CORRECT_PASSWORD
        )
        assert replacement._keystore_unlocked is True
        assert replacement.list_kyber_keys() == []
        assert replacement.list_dilithium_keys() == []

        replacement.generate_kyber_keypair("Kyber512")
        assert _read_keystore_bytes(keystore_dir) != original_bytes


class TestKeyRotationLifetime:
    """Issue #32: rotation must use the key manager's authoritative lifetime"""

    def test_rotation_manager_initializes(self, keystore_dir):
        km, _, _ = _make_populated_keystore(keystore_dir)

        rotation = KeyRotationManager(km)
        assert rotation.key_manager is km
        assert rotation.rotation_schedule == {}
        assert rotation.schedule_rotation("any-key", rotation_interval_days=90) is True
        assert rotation.check_rotation_needed() == []

    def test_configured_key_lifetime_is_read_correctly(self, keystore_dir):
        km, kyber, _ = _make_populated_keystore(keystore_dir)
        assert km.key_lifetime_days == 30

        rotation = KeyRotationManager(km)
        before = time.time()
        new_key = rotation.rotate_key(kyber.key_id)
        assert new_key is not None

        expected_expiry = before + 30 * 24 * 3600
        assert abs(new_key.expires_at - expected_expiry) < 60

    def test_keys_within_lifetime_are_not_rotated_prematurely(self, keystore_dir):
        km, kyber, dilithium = _make_populated_keystore(keystore_dir)

        assert not kyber.is_expired()
        assert not dilithium.is_expired()
        assert kyber.time_until_expiry() > 0

        rotation = KeyRotationManager(km)
        rotation.schedule_rotation(kyber.key_id, rotation_interval_days=90)
        rotation.schedule_rotation(dilithium.key_id, rotation_interval_days=90)
        assert rotation.check_rotation_needed() == []

    def test_expired_keys_are_identified_correctly(self, keystore_dir):
        km, _, _ = _make_populated_keystore(keystore_dir)

        expired = KyberKeyPair(
            private_key=b"\x01" * 32,
            public_key=b"\x02" * 32,
            algorithm="Kyber512",
            expires_at=time.time() - 10,
        )
        assert expired.is_expired()
        assert expired.time_until_expiry() == 0

        km._kyber_keys[expired.key_id] = expired
        assert km.get_kyber_keypair(expired.key_id).is_expired()

        expired_dilithium = DilithiumKeyPair(
            private_key=b"\x03" * 32,
            public_key=b"\x04" * 32,
            algorithm="Dilithium2",
            expires_at=time.time() - 10,
        )
        assert expired_dilithium.is_expired()

    def test_rotation_succeeds_when_conditions_are_met(self, keystore_dir):
        km, _, dilithium = _make_populated_keystore(keystore_dir)

        rotation = KeyRotationManager(km)
        rotation.schedule_rotation(dilithium.key_id, rotation_interval_days=1)

        new_key = rotation.rotate_key(dilithium.key_id)

        assert new_key is not None
        assert new_key.algorithm == dilithium.algorithm
        assert new_key.key_id != dilithium.key_id
        assert new_key.expires_at is not None

        schedule = rotation.rotation_schedule[dilithium.key_id]
        assert schedule["last_rotation"] >= time.time() - 60
        assert rotation.check_rotation_needed() == []

    def test_unknown_key_returns_none_without_side_effects(self, keystore_dir):
        km, _, _ = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)

        rotation = KeyRotationManager(km)
        assert rotation.rotate_key("does-not-exist") is None
        assert _read_keystore_bytes(keystore_dir) == original_bytes

    @pytest.mark.parametrize("invalid_lifetime", [0, -5, "30", None, 2.5, True])
    def test_invalid_lifetime_produces_controlled_error(self, keystore_dir, invalid_lifetime):
        km, kyber, _ = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)
        km.key_lifetime_days = invalid_lifetime

        rotation = KeyRotationManager(km)
        with pytest.raises(PostQuantumCryptoError, match="key_lifetime_days"):
            rotation.rotate_key(kyber.key_id)

        assert km.get_kyber_keypair(kyber.key_id) is not None
        assert _read_keystore_bytes(keystore_dir) == original_bytes

    def test_missing_lifetime_attribute_produces_controlled_error(self, keystore_dir):
        km, kyber, _ = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)
        del km.key_lifetime_days

        rotation = KeyRotationManager(km)
        with pytest.raises(PostQuantumCryptoError, match="key_lifetime_days"):
            rotation.rotate_key(kyber.key_id)

        assert km.get_kyber_keypair(kyber.key_id) is not None
        assert _read_keystore_bytes(keystore_dir) == original_bytes

    def test_rotation_failure_does_not_corrupt_existing_keys(self, keystore_dir):
        km, kyber, dilithium = _make_populated_keystore(keystore_dir)
        original_bytes = _read_keystore_bytes(keystore_dir)
        km.key_lifetime_days = 0

        rotation = KeyRotationManager(km)
        with pytest.raises(PostQuantumCryptoError):
            rotation.rotate_key(kyber.key_id)
        with pytest.raises(PostQuantumCryptoError):
            rotation.rotate_key(dilithium.key_id)

        assert km.get_kyber_keypair(kyber.key_id) is not None
        assert km.get_dilithium_keypair(dilithium.key_id) is not None

        reopened = PostQuantumKeyManager(
            keystore_path=keystore_dir, master_password=CORRECT_PASSWORD
        )
        assert reopened.get_kyber_keypair(kyber.key_id) is not None
        assert reopened.get_dilithium_keypair(dilithium.key_id) is not None
        assert _read_keystore_bytes(keystore_dir) == original_bytes

    def test_revocation_and_historical_keys_remain_functional(self, keystore_dir):
        km, kyber, dilithium = _make_populated_keystore(keystore_dir)

        rotation = KeyRotationManager(km)
        new_dilithium = rotation.rotate_key(dilithium.key_id)

        assert km.get_dilithium_keypair(dilithium.key_id) is not None
        assert km.get_dilithium_keypair(new_dilithium.key_id) is not None

        revocation = KeyRevocationManager(km)
        assert revocation.revoke_key_with_reason(kyber.key_id, reason="superseded") is True
        assert km.is_key_revoked(kyber.key_id)
        assert km.get_kyber_keypair(kyber.key_id) is None
        assert "superseded" in revocation.get_revocation_list()["revoked_keys"][0]["reason"]

        reopened = PostQuantumKeyManager(
            keystore_path=keystore_dir, master_password=CORRECT_PASSWORD
        )
        assert reopened.is_key_revoked(kyber.key_id)
        assert reopened.get_dilithium_keypair(new_dilithium.key_id) is not None
