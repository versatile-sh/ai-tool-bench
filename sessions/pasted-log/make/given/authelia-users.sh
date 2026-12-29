hash=$(authelia crypto hash generate argon2 --memory 1024 --iterations 1 --parallelism 1 --password example-1 | sed 's/^Digest: //')
cat > /tmp/users.yml <<X
users:
  ada: {disabled: false, displayname: Ada, password: "$hash", email: ada@example.com, groups: [till]}
  bo: {disabled: false, displayname: Bo, password: "$hash", email: bo@example.com, groups: []}
X
