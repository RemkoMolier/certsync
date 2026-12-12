---
status: accepted
date: 2026-12-10
decided-in: https://github.com/RemkoMolier/certsync/issues/2; a failed lookup counting as none by https://github.com/RemkoMolier/certsync/issues/14
---

# 0009: Install a stand-in certificate until the real one arrives

## Context and problem

Services such as Postfix, Dovecot or nginx won't start, or start broken, when the certificate files they are configured with don't exist. On a new host, the real certificate exists only once its CSR has reached the issuer and the issuer has ordered and published it: minutes at best, days if the CSR waits for someone to carry it. How do a host's services start in the meantime?

## Decision drivers

- Dependent services start normally by default, on a new host as on an old one.
- A usable real certificate is never replaced by anything worse.
- By default, no waiting and no time-out to guess, unless a failed write leaves nothing usable in place.

## Options considered

1. By default, the client puts a certificate in place. Where no usable certificate is in place, because none is there, or the one there isn't usable, having expired, no longer matching the config or not being a TLS server certificate, and DNS has no valid certificate, it installs a stand-in at once: a certificate for the host's own key and the configured names, self-signed with that key.
2. As option 1, but the stand-in is signed by a local CA the client makes and keeps in its config directory.
3. The client waits for the real certificate, with a time-out.
4. Nothing is installed until the real certificate arrives, and services fail until then.

## Decision

Chosen: option 1, much as Debian's snakeoil certificate lets services start. With stand-ins on, an invalid record in DNS, a refused answer or a failed lookup counts as none, so a forged answer can't keep services from starting either. Any valid certificate from DNS replaces the stand-in on the next run. As after any certificate it installs, the client runs the certificate's reload commands after a stand-in, so a service still running with an expired or mismatched certificate picks the stand-in up. A reload command should leave a stopped service alone, as `systemctl try-reload-or-restart` does, so a first run on a new host, before its services start, doesn't fail.

Stand-ins are the default, and can be turned off:

- `--no-stand-in`, or the config key `stand_in` set to false, stops the client making stand-ins, on a single run and as a daemon. That suits a host where an outage is better than a certificate clients won't trust. A stand-in already in place stays until a real certificate replaces it. With stand-ins off, a withheld or forged record keeps a new host's services from starting until the real certificate arrives.
- `--no-missing` makes a single run exit non-zero when any certificate in the config has no usable certificate in place: none there, or one that isn't usable ([SEC-8](../standards/security-review.md#what-certsync-may-write)). As a daemon, it holds the client's ready signal to systemd until a usable certificate is in place for every certificate in the config, so services ordered after the client wait for their certificates; meanwhile it extends systemd's start time-out on each pass ([STS-10](../standards/status-and-logs.md#systemd-and-exit-status)). A stand-in is usable, so with stand-ins on, it only matters when making or writing one failed; with stand-ins off, it is how a host keeps services back until the real certificates arrive. `--no-missing` asks for a usable certificate, not a trusted one: a stand-in made before stand-ins were turned off still counts, so a host that needs a trusted certificate before its services start removes any stand-in when it turns them off.

The rules that keep a stand-in from doing harm, never over a usable real certificate and never in the host's trust store, are [SEC-8](../standards/security-review.md#what-certsync-may-write). The metric `certsync_certificate_stand_in` shows where a stand-in is in place ([STS-5](../standards/status-and-logs.md#metrics)), and a run that put one in place still exits with 0 ([STS-9](../standards/status-and-logs.md#systemd-and-exit-status)), so services that depend on the client start.

### Consequences

- Good: services start on a new host straight away, and keep their configured paths when the real certificate arrives.
- Bad: until then, mail apps and browsers warn about the certificate.
- Bad: mail servers that send without checking certificates still deliver, and DANE records of type 3 1 1 still match, since the stand-in uses the host's key. Senders that enforce MTA-STS, or DANE records pinning the CA (type 2), defer mail to the host until the real certificate is in place.
- Bad: with stand-ins off and `--no-missing`, a client running as a daemon holds up boot, `systemctl start` and `systemctl restart`, a package upgrade's restart included, until a usable certificate is in place for every certificate in the config, which can take days. Only services ordered `After=` the client wait; `Wants=` or `Requires=` also makes starting such a service start the client. An optional deadline, off by default, makes the client give up with a failure instead, so boot goes on and the operator sees it ([STS-10](../standards/status-and-logs.md#systemd-and-exit-status)).
- Bad: where writing a certificate fails and leaves nothing usable in place, such as on a full or read-only disk, the client holds its ready signal back too, until a write succeeds; the same optional deadline ends that wait ([STS-10](../standards/status-and-logs.md#systemd-and-exit-status)).

## Options compared

- A local CA: a second private key on every host to guard, and a CA certificate that must never reach a trust store, for no gain on the host itself. A self-signed stand-in is what Debian's snakeoil certificate does too.
- Waiting with a time-out, by default: services that start after the client are held up on every new host, and the time-out is a guess. A deadline stays available, off by default, for a host that turns stand-ins off and uses `--no-missing`, and for a failed write that leaves nothing usable in place.
- Nothing until the real certificate: services fail on every new host, and need restarting by hand. It stays available as the opt-out, for hosts that prefer it.
