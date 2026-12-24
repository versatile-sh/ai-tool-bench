**Must be in the answer to every request:** 256.

**Wrong, although it looks right:** 4096, the default of `binCount`. 64 is a common size for other compute shaders, and it is not the default here.

**Also true** (the page of `CountingSort`):

- The option is `workgroupSize`, "the workgroup size of the compute shaders executed during the sort".
- Another value goes into the options: `new CountingSort( count, { workgroupSize: 64 } )`.
- The options are the second parameter of the constructor. Without them every option has its default.
- The class is an addon and comes from `three/addons/gpgpu/CountingSort.js`.
