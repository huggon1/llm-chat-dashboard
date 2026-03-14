import * as esbuild from "esbuild";

const watch = process.argv.includes("--watch");

const commonOptions = {
  bundle: true,
  target: "chrome120",
  format: "iife",
  sourcemap: true,
};

const entries = [
  {
    entryPoints: ["src/background/service-worker.ts"],
    outfile: "dist/service-worker.js",
  },
  {
    entryPoints: ["src/content/content-script.ts"],
    outfile: "dist/content-script.js",
  },
  {
    entryPoints: ["src/inject/page-script.ts"],
    outfile: "dist/page-script.js",
  },
  {
    entryPoints: ["src/popup/popup.ts"],
    outfile: "dist/popup.js",
  },
];

async function build() {
  for (const entry of entries) {
    if (watch) {
      const ctx = await esbuild.context({ ...commonOptions, ...entry });
      await ctx.watch();
      console.log(`Watching ${entry.entryPoints[0]}...`);
    } else {
      await esbuild.build({ ...commonOptions, ...entry });
      console.log(`Built ${entry.outfile}`);
    }
  }
}

build().catch((err) => {
  console.error(err);
  process.exit(1);
});
