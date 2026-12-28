**Must be in the answer to every request:** 531410 bytes, the size of the whole file `icons-pe64.dll`. `531,410` and about 531.41 kB are the same.

**Wrong, although it looks right:** 531186, which is the size of the 32 bit dll. 262184 or 1064, which are sizes of single resources. 531122.

**Also true** (the file):

- `icons-pe64.dll` has the format `pe32-plus`. `icons-pe32.dll` has the format `pe32`.
- The 64 bit dll is 224 bytes larger than the 32 bit one.
- Each dll has six resources. Their offsets and sizes are the same in both.
- The largest resources have 262184 bytes, at offsets 3440 and 266688.
- The entry also records a sha256, which starts with `bea4d008`.
- The size is that of the dll itself, not of the packed `deflate_base64` text.
