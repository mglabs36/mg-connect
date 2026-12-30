#!/usr/bin/env bash
# Ekran görüntülerini küçültüp günlüğe yazar (geliştirirken indirmeden bakabilmek için)
for f in "$1"/*.png; do [ -f "$f" ] || continue; convert "$f" -resize '1100x1100>' -quality 72 /tmp/k.jpg; echo "GORUNTU $(basename "$f" .png) $(base64 -w0 /tmp/k.jpg)"; done
