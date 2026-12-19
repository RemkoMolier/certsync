# Reference

Exact descriptions to look things up in: config keys, record formats, commands, files and metrics.

Planned:

- The issuer's and the client's config files.
- The record format: names, the hash, and the CERT records for certificates and CA certificates. Until then, the [record names standard](../standards/record-names.md) is the source.
- The command line. `certsync client add` writes a certificate's config and its CSR; `certsync csr` writes only a CSR.

Values already decided, until these pages exist:

- **Run interval** as a daemon: every 15 minutes, plus up to a minute at random ([RFC #2](https://github.com/RemkoMolier/certsync/issues/2)).
- **Config format:** JSON, YAML or TOML, chosen by the file's extension; `certsync client add` writes JSON ([RFC #5](https://github.com/RemkoMolier/certsync/issues/5)).
- **Environment overrides:** `CERTSYNC_`, then the key path in capitals, with `__` between levels; `CERTSYNC_DNS__KEY` sets `dns.key` ([RFC #5](https://github.com/RemkoMolier/certsync/issues/5)).
- **Stand-ins:** on by default; `--no-stand-in` or `stand_in` set to false turns them off; `--no-missing` makes a single run fail, and holds a daemon's ready signal, while a certificate in the config has no usable certificate in place ([RFC #2](https://github.com/RemkoMolier/certsync/issues/2)).
- **Readiness deadline:** the config key `ready_timeout`, off by default, limits how long a daemon holds its ready signal back; when it runs out, the client exits non-zero ([STS-10](../standards/status-and-logs.md#systemd-and-exit-status)).
- **Host key:** of type `ecdsa-p384` by default, or `ecdsa-p256`, `rsa-3072` or `rsa-4096`; any other type is refused. It belongs to a configured owner, such as the client's user, in a folder of its own that the owner can write, such as `/var/lib/certsync/`, inside folders that only root can write. certsync makes or uses it as that owner, or as root, which refuses a folder that anyone but root and the owner can write. A new key is written with mode 0600, or 0640 with a configured group of the services that use it. An existing key is never overwritten, and is refused unless the owner holds it, when it is a symbolic link or larger than 64 KiB, when anyone else can access it beyond that group reading it, or when it is encrypted: certsync signs with it unattended, so the key's file is protected by its owner and mode instead ([#52](https://github.com/RemkoMolier/certsync/issues/52)).
- The metrics file and the log fields. Until then, the [status and logs standard](../standards/status-and-logs.md) is the source.
