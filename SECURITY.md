# Security Policy

## Supported Versions

| Version | Supported |
|---------|-----------|
| 2.2.x (FreeMium) | Yes |
| < 2.2 | No |

## Reporting a Vulnerability

If you discover a security vulnerability in lib_sina_crypt, please report it responsibly.

**Email**: security@sinainsight.eu

Please include:

- Description of the vulnerability
- Steps to reproduce
- Potential impact assessment
- Suggested fix (if any)

**Response time**: We acknowledge reports within 48 hours and aim to provide a fix or mitigation within 7 business days for critical issues.

**Scope**: This policy covers the lib_sina_crypt library (C core, Go/Python/Rust/Node.js bindings). It does not cover the FreeMium demo applications or documentation.

## Responsible Disclosure

We ask that you:

1. Do not publicly disclose the vulnerability before we have had a chance to address it
2. Do not exploit the vulnerability beyond what is necessary to demonstrate it
3. Do not access or modify data belonging to other users

We will credit reporters who follow responsible disclosure in our release notes (unless you prefer to remain anonymous).

## Cryptographic Design

lib_sina_crypt uses AES-256-GCM with a patented deterministic monotonic nonce (INPI FR2601046). The nonce design eliminates the nonce-reuse catastrophe inherent in random-nonce AES-GCM.

For a detailed security analysis, see the [whitepaper (EN)](https://github.com/sinainsight/lib-sina-crypt/releases/download/v2.2.0-freemium/lib_sina_crypt-gdpr-encryption-whitepaper.pdf) or [whitepaper (FR)](https://github.com/sinainsight/lib-sina-crypt/releases/download/v2.2.0-freemium/lib_sina_crypt-chiffrement-rgpd-bases-de-donnees.pdf).
