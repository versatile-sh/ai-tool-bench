#!/bin/sh
said=$(node test/index.js 2>&1) && [ -z "$said" ] || { echo "$said"; exit 1; }
