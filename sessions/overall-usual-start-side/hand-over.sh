#!/bin/sh
# Puts the file that a job hands over where the agent reads it, printed by the words of this call, and says in which
# folder the agent starts: an empty one for a pasted text, and the project for every other job. The file
# gets its own name first, because Setsuzoku tells its kind by the name.
set -e
: >~/given.txt
echo /work/repo >~/folder
[ -n "$PASTED" ] || exit 0
cp "$PASTED" "/tmp/$NAMED"
"$@" "/tmp/$NAMED" >~/given.txt
mkdir ~/chat
echo ~/chat >~/folder
