# Passwords

Password rules, Argon2id hashes and temporary passwords, per [REQ-004](../../../requirements/features/REQ-004-player-identity.md) and [ADR-009](../../../design/decisions/ADR-009-name-and-password.md).

## Word lists

| File | Source |
|---|---|
| `common.txt.gz` | The entries of 8 or more characters, in lower case, among the 100,000 most common passwords in [SecLists](https://github.com/danielmiessler/SecLists) (`Passwords/Common-Credentials/xato-net-10-million-passwords-100000.txt`), MIT license, copyright (c) 2018 Daniel Miessler |
| `words.txt` | The 2,048 English words of [BIP-39](https://github.com/bitcoin/bips/blob/master/bip-0039/english.txt), MIT license, used for temporary passwords |

To make `common.txt.gz` again from the downloaded list `FILE`:

```sh
awk 'length>=8{print tolower($0)}' FILE | tr -d '\r' | LC_ALL=C sort -u | gzip -9n > common.txt.gz
```
