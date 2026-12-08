#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Test script to verify OQS (Open Quantum Safe) library fix

This script tests the correct python-oqs package installation and usage.

Exit codes:
    0 - all tests passed
    1 - one or more tests failed (including invalid signature acceptance,
        backend errors, or a missing OQS backend)
"""

import hashlib
import os
import sys
import tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))


def _verify_signature(sig, message, signature, public_key):
    """Return True only when the backend accepts the signature.

    A backend error while verifying is treated as a rejected (invalid)
    signature, never as a success.
    """
    try:
        return bool(sig.verify(message, signature, public_key))
    except Exception as e:
        print("      Signature rejected ({}: {})".format(type(e).__name__, e))
        return False


def _report_check(name, ok):
    print("   [{}] {}".format("OK" if ok else "FAIL", name))
    return ok


def test_oqs_import():
    """Test OQS import and basic functionality"""
    print("🔍 Testing OQS (Open Quantum Safe) library...")
    print("=" * 50)

    try:
        # Test direct import
        print("1. Testing direct OQS import...")
        import oqs

        print("   [OK] OQS imported successfully")
    except ImportError as e:
        print("   [ERROR] OQS import failed: {}".format(e))
        print("\n[SOLUTION]")
        print("   1. Uninstall the wrong package: pip uninstall oqs")
        print("   2. Install the correct package: pip install python-oqs")
        print("   3. Run this test again")
        return False
    except Exception as e:
        print("   [ERROR] Unexpected error during OQS import: {}".format(e))
        return False

    try:
        # Test Signature class
        print("2. Testing Signature class...")
        try:
            sig = oqs.Signature("Dilithium2")
            print("   [OK] Signature class available")

            # Test basic operations
            public_key = sig.generate_keypair()
            private_key = sig.export_secret_key()
            print("   [OK] Generated Dilithium2 key pair")
            print("      Public key length: {} bytes".format(len(public_key)))
            print("      Private key length: {} bytes".format(len(private_key)))

            # Test signing
            message = b"Hello, post-quantum world!"
            signature = sig.sign(message)
            print("   [OK] Generated signature (length: {} bytes)".format(len(signature)))

            # Test verification semantics: valid input must verify, every
            # mutated input must be rejected
            wrong_key_sig = oqs.Signature("Dilithium2")
            wrong_public_key = wrong_key_sig.generate_keypair()
            tampered_signature = signature[:-1] + bytes([signature[-1] ^ 0x01])

            checks = [
                (
                    "valid signature and original message verify",
                    _verify_signature(sig, message, signature, public_key) is True,
                ),
                (
                    "modified message is rejected",
                    _verify_signature(sig, b"Hello, post-quantum world!!", signature, public_key)
                    is False,
                ),
                (
                    "modified signature is rejected",
                    _verify_signature(sig, message, tampered_signature, public_key) is False,
                ),
                (
                    "wrong public key is rejected",
                    _verify_signature(sig, message, signature, wrong_public_key) is False,
                ),
                (
                    "empty signature is rejected",
                    _verify_signature(sig, message, b"", public_key) is False,
                ),
                (
                    "malformed signature is rejected",
                    _verify_signature(sig, message, b"\x00" * 64, public_key) is False,
                ),
            ]

            all_checks_passed = True
            for name, ok in checks:
                all_checks_passed = _report_check(name, ok) and all_checks_passed

            if not all_checks_passed:
                print("   [ERROR] Dilithium verification does not reject invalid input")
                return False

        except AttributeError as e:
            print("   [ERROR] Signature class error: {}".format(e))
            return False
        except Exception as e:
            print("   [ERROR] Signature operations error: {}".format(e))
            return False

        # Test KeyEncapsulation class
        print("3. Testing KeyEncapsulation class...")
        try:
            kem = oqs.KeyEncapsulation("Kyber512")
            print("   [OK] KeyEncapsulation class available")

            # Test basic operations
            public_key = kem.generate_keypair()
            private_key = kem.export_secret_key()
            print("   [OK] Generated Kyber512 key pair")
            print("      Public key length: {} bytes".format(len(public_key)))
            print("      Private key length: {} bytes".format(len(private_key)))

        except AttributeError as e:
            print("   [ERROR] KeyEncapsulation class error: {}".format(e))
            return False
        except Exception as e:
            print("   [ERROR] KeyEncapsulation operations error: {}".format(e))
            return False

        print("\n[SUCCESS] All OQS tests passed!")
        return True

    except Exception as e:
        print("   [ERROR] Unexpected error: {}".format(e))
        return False


def test_drp_pq_modules():
    """Test DRP post-quantum modules"""
    print("\n[TEST] Testing DRP post-quantum modules...")
    print("=" * 50)

    try:
        # Test pq_keys module
        print("1. Testing pq_keys module...")
        try:
            from src.crypto.post_quantum.pq_keys import (
                PostQuantumKeyManager,
                generate_dilithium_keypair,
                generate_kyber_keypair,
            )
        except ImportError as e:
            print("   [ERROR] DRP module import failed: {}".format(e))
            return False

        print("   [OK] pq_keys module imported successfully")

        # Test key generation
        print("2. Testing key generation...")
        try:
            kyber_key = generate_kyber_keypair("Kyber768")
            print("   [OK] Generated Kyber key: {}".format(kyber_key.key_id))

            dilithium_key = generate_dilithium_keypair("Dilithium3")
            print("   [OK] Generated Dilithium key: {}".format(dilithium_key.key_id))

        except Exception as e:
            print("   [ERROR] Key generation failed: {}".format(e))
            return False

        # Test key manager in an isolated temporary keystore
        print("3. Testing key manager...")
        try:
            with tempfile.TemporaryDirectory(prefix="drp_oqs_test_") as keystore_dir:
                km = PostQuantumKeyManager(keystore_path=keystore_dir)
                stored_kyber = km.generate_kyber_keypair("Kyber512", expires_in_days=30)
                stored_dilithium = km.generate_dilithium_keypair("Dilithium2", expires_in_days=30)
                print("   [OK] Key manager operations successful")
                print("      Stored Kyber key: {}".format(stored_kyber.key_id))
                print("      Stored Dilithium key: {}".format(stored_dilithium.key_id))

        except Exception as e:
            print("   [ERROR] Key manager failed: {}".format(e))
            return False

        print("\n[SUCCESS] All DRP post-quantum module tests passed!")
        return True

    except Exception as e:
        print("   [ERROR] Unexpected error: {}".format(e))
        return False


def main():
    """Main test function; returns 0 on success and 1 on any failure"""
    print("[START] DRP OQS Fix Verification Test")
    print("=" * 60)

    # Test OQS library
    oqs_ok = test_oqs_import()

    if oqs_ok:
        # Test DRP modules
        drp_ok = test_drp_pq_modules()
    else:
        drp_ok = False

    print("\n" + "=" * 60)

    if oqs_ok and drp_ok:
        print("\n[SUCCESS] ALL TESTS PASSED!")
        print("[OK] OQS library is working correctly")
        print("[OK] DRP post-quantum modules are working correctly")
        print("\n[INFO] You can now use the DRP post-quantum features!")
        return 0

    if not oqs_ok:
        print("\n[ERROR] OQS library tests failed")
        print("[INFO] Install the correct package: pip install python-oqs")
    else:
        print("\n[ERROR] DRP module tests failed")
        print("[INFO] Check the error messages above for details")
    return 1


if __name__ == "__main__":
    sys.exit(main())
