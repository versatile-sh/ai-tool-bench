node -e 'import("./index.js").then(({ createNanoEvents: c }) => { const e = c(); e.on("a", () => { throw 1 }); e.emit("a"); process.exit(1) }).catch(() => process.exit(0))'
