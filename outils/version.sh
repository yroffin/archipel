#!/bin/sh
# Donne la version du jeu (décision 0008) : MAJEUR.MINEUR vient de VERSION, puis vient le nombre de commits depuis que VERSION a
# changé. « -dev » dit que quelque chose n'est pas encore commité.
set -eu
cd "$(dirname "$0")/.."

if ! git rev-parse --verify -q HEAD > /dev/null 2>&1; then
  echo dev # les sources, sans leur histoire
  exit 0
fi
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "version.sh : copie partielle du dépôt, les commits ne se comptent pas (git fetch --unshallow)" >&2
  exit 1
fi

ligne=$(cat VERSION)
if ! printf '%s\n' "$ligne" | grep -Eqx '(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'; then
  echo "version.sh : VERSION doit contenir MAJEUR.MINEUR, pas « $ligne »" >&2
  exit 1
fi

correctif=0
if [ -z "$(git status --porcelain -- VERSION)" ]; then
  correctif=$(git rev-list --count "$(git log -1 --format=%H -- VERSION)..HEAD")
fi
suite=
if [ -n "$(git status --porcelain)" ]; then suite=-dev; fi
echo "$ligne.$correctif$suite"
