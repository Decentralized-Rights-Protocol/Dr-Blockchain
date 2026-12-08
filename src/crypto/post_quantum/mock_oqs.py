"""
Mock implementation of liboqs for Python 3.8 compatibility

This provides a mock implementation of the oqs library for demonstration
purposes when the real liboqs is not available.
"""

import hashlib
import secrets
from typing import Any, Dict


class MockKeyEncapsulation:
    """Mock CRYSTALS-Kyber key encapsulation"""

    def __init__(self, algorithm: str):
        self.algorithm = algorithm

    def generate_keypair(self) -> bytes:
        """Generate mock public key"""
        return secrets.token_bytes(1568)  # Kyber-768 public key size

    def export_secret_key(self) -> bytes:
        """Export mock private key"""
        return secrets.token_bytes(2400)  # Kyber-768 private key size

    def import_secret_key(self, key: bytes):
        """Import mock private key"""
        pass

    def __enter__(self):
        return self

    def __exit__(self, *args):
        pass


class MockSignature:
    """Mock CRYSTALS-Dilithium signature

    The mock has no real Dilithium security, but it must still reject tampered
    messages, modified signatures, and mismatched public keys so that callers
    never observe a false positive verification result from the fallback.
    """

    MOCK_SIGNATURE_SIZE = 3293  # Dilithium3 signature size

    def __init__(self, algorithm: str):
        self.algorithm = algorithm
        self._generated_public_key: bytes = None
        self._imported_public_key: bytes = None

    def _mock_signature(self, public_key: bytes, message: bytes) -> bytes:
        core = hashlib.sha256(public_key + message).digest()
        repetitions = self.MOCK_SIGNATURE_SIZE // len(core) + 1
        return (core * repetitions)[: self.MOCK_SIGNATURE_SIZE]

    def generate_keypair(self) -> bytes:
        """Generate mock public key"""
        self._generated_public_key = secrets.token_bytes(1952)  # Dilithium3 public key size
        return self._generated_public_key

    def export_secret_key(self) -> bytes:
        """Export mock private key"""
        return secrets.token_bytes(4000)  # Dilithium3 private key size

    def import_secret_key(self, key: bytes):
        """Import mock private key"""
        pass

    def import_public_key(self, key: bytes):
        """Import mock public key"""
        self._imported_public_key = bytes(key)

    def sign(self, message: bytes) -> bytes:
        """Generate mock signature"""
        if self._generated_public_key is None:
            raise ValueError("mock signature object has no generated key pair")
        return self._mock_signature(self._generated_public_key, message)

    def verify(self, message: bytes, signature: bytes) -> bool:
        """Verify mock signature against the imported (or generated) public key"""
        public_key = self._imported_public_key
        if public_key is None:
            return False
        return signature == self._mock_signature(public_key, message)

    def __enter__(self):
        return self

    def __exit__(self, *args):
        pass


# Mock oqs module
class MockOQS:
    """Mock oqs module"""

    @staticmethod
    def KeyEncapsulation(algorithm: str) -> MockKeyEncapsulation:
        return MockKeyEncapsulation(algorithm)

    @staticmethod
    def Signature(algorithm: str) -> MockSignature:
        return MockSignature(algorithm)


# Replace oqs import
try:
    import oqs  # This is correct for python-oqs package

    print("✅ Real liboqs available - using actual post-quantum crypto")
except ImportError:
    print("⚠️  liboqs not available - using mock implementation for demo")
    oqs = MockOQS()
