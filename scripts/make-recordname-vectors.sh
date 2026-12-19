#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Makes the record-name test vectors in testdata/recordname: CASE.csr for
# each case, and vectors.json with the names, HASH, KEYHASH, challenge and
# index names that docs/standards/record-names.md gives each CSR, or the
# kind of refusal. It works them out with openssl and coreutils, not with
# certsync's code, so the tests don't check that code against itself.
# Each case also lists its CSR's dNSNames as written, under "dns".
#
# RN-10 limits record names, not names. So a case whose challenge or
# index name would be longer than 253 characters keeps its names, HASH
# and KEYHASH, and that challenge or index name is written "too-long",
# the kind of refusal it earns, instead.
#
# Every run makes new keys, so every CSR and hash changes. The private
# keys stay in a temporary directory that is deleted on exit; none is
# ever written to the repository (SEC-1).
set -eu
export LC_ALL=C

cd "$(dirname "$0")/.."
out=testdata/recordname
zone=_certsync.example.net
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# dir_sect is the directoryName of the dirname-san case.
cat >"$tmp/openssl.cnf" <<'EOF'
[req]
distinguished_name = dn
[dn]
[dir_sect]
CN = admin
EOF

# csr NAME KEYTYPE SUBJECT SAN writes $out/NAME.csr for a new key, with
# SAN as the subjectAltName extension, or without one if SAN is empty.
csr() {
	case $2 in
	p256) openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 ;;
	p384) openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-384 ;;
	rsa) openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 ;;
	esac >"$tmp/key.pem"
	file=$out/$1.csr subject=$3
	set -- ${4:+-addext "subjectAltName=$4"}
	openssl req -new -config "$tmp/openssl.cnf" -key "$tmp/key.pem" \
		-subj "$subject" -out "$file" "$@"
	rm "$tmp/key.pem"
}

# list prints its standard input's lines as a JSON list of strings.
list() {
	sed 's/.*/"&"/' | paste -sd, - | sed 's/,/, /g; s/.*/[&]/'
}

# hex prints its argument's bytes in hexadecimal.
hex() {
	printf '%s' "$1" | od -An -tx1 | tr -d ' \n'
}

# label prints a label of N letters a.
label() {
	printf "%0${1}d" 0 | tr 0 a
}

# limit writes each line of its standard input, or "too-long" for one
# longer than 253 characters (RN-10).
limit() {
	awk '{ print (length($0) > 253 ? "too-long" : $0) }'
}

# accept NAME KEYTYPE SUBJECT DNSNAME... adds a CSR to accept.
accept() {
	name=$1 keytype=$2 subject=$3
	shift 3
	san=$(printf 'DNS:%s,' "$@")
	csr "$name" "$keytype" "$subject" "${san%,}"
	openssl req -in "$out/$name.csr" -pubkey -noout |
		openssl pkey -pubin -outform DER >"$tmp/spki.der"
	# RN-2 and RN-3: lowercase, remove duplicates, sort bytewise.
	names=$(printf '%s\n' "$@" | tr 'A-Z' 'a-z' | sort -u)
	# RN-4 and RN-5: the key, then the names joined by newlines.
	hash=$({ cat "$tmp/spki.der"; printf '%s' "$names"; } | sha256sum | cut -c1-32)
	keyhash=$(sha256sum <"$tmp/spki.der" | cut -c1-32)
	cat >>"$tmp/cases" <<EOF
    {
      "case": "$name",
      "dns": $(printf '%s\n' "$@" | list),
      "names": $(printf '%s\n' "$names" | list),
      "hash": "$hash",
      "keyhash": "$keyhash",
      "challenge": $(printf '%s\n' "$names" | sed "s/^\*\.//; s/\$/.challenge.$zone/" | limit | list),
      "index": $(printf '%s\n' "$names" | sed "s/^\*\./_wildcard./; s/\$/.idx.$zone/" | limit | list)
    },
EOF
}

# refuse NAME KIND OFFENDING SUBJECT SAN DNSNAME... adds a CSR to refuse
# as KIND, with an error that names OFFENDING. The DNSNAMEs are the
# dNSNames in SAN, as Go's x509 package reads them. Checked as a list of
# names, as a client's config gives them, they earn the same refusal
# only for the invalid-name and no-dns-name kinds; the not-dns-name and
# common-name refusals need the CSR.
refuse() {
	name=$1 kind=$2 offending=$3
	csr "$name" p256 "$4" "$5"
	shift 5
	cat >>"$tmp/cases" <<EOF
    {"case": "$name", "dns": $(printf '%s\n' "$@" | sed '/^$/d' | list), "refuse": "$kind", "offending": "$offending"},
EOF
}

mkdir -p "$out"
rm -f "$out"/*.csr "$out/vectors.json"

accept wildcard p256 / '*.example.org' example.org
accept idn p256 / XN--Bcher-KVA.example.org
accept duplicates p256 / www.example.org Example.org example.org
accept common-name p256 /CN=WWW.Example.org www.example.org example.org
accept p384 p384 / p384.example.org
accept rsa rsa / rsa.example.org
# RN-10: with this zone, a challenge name is 32 characters longer than
# its name, and an index name 26, or 34 for a wildcard's.
three=$(label 63).$(label 63).$(label 63)
accept challenge-253 p256 / "$three.$(label 17).example.org"
accept challenge-254 p256 / "$three.$(label 18).example.org"
accept wildcard-index-254 p256 / "*.$three.$(label 14).example.org"

refuse ip-san not-dns-name 192.0.2.1 / DNS:example.org,IP:192.0.2.1 example.org
refuse email-san not-dns-name admin@example.org / DNS:example.org,email:admin@example.org example.org
# A URI may hold a password, so a refusal names a URI SAN by its type only (GO-13).
refuse uri-san not-dns-name uniformResourceIdentifier / DNS:example.org,URI:https://example.org/ example.org
refuse othername-san not-dns-name otherName / 'DNS:example.org,otherName:1.3.6.1.4.1.311.20.2.3;UTF8:admin@example.org' example.org
refuse dirname-san not-dns-name directoryName / DNS:example.org,dirName:dir_sect example.org
# A dNSName [2] that is constructed, not primitive, around www.example.org.
refuse constructed-san not-dns-name 'constructed dNSName' / \
	"DER:3020820b$(hex example.org)a211160f$(hex www.example.org)" example.org
refuse cn-not-among-names common-name other.example.org /CN=other.example.org DNS:example.org example.org
refuse second-cn-not-among-names common-name other.example.org /CN=other.example.org/CN=example.org DNS:example.org example.org
refuse no-san no-dns-name '' / ''
refuse empty-san no-dns-name '' / DER:3000
long=$(label 64).example.org
refuse long-label invalid-name "$long" / "DNS:example.org,DNS:$long" example.org "$long"
for bad in leading-hyphen:-www.example.org trailing-hyphen:www-.example.org \
	underscore:_www.example.org 'star-in-label:a*.example.org' \
	'star-not-first:www.*.example.org' 'bare-star:*' trailing-dot:example.org. \
	empty-label:www..example.org; do
	refuse "${bad%%:*}" invalid-name "${bad#*:}" / "DNS:example.org,DNS:${bad#*:}" example.org "${bad#*:}"
done

{
	printf '{\n  "zone": "%s",\n  "cases": [\n' "$zone"
	sed '$ s/,$//' "$tmp/cases"
	printf '  ]\n}\n'
} >"$out/vectors.json"
