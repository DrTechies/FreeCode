// freecode's "+" menu sidecar: design-systems and plugins lists.
// compiled ahead of time to ../dist/menu.js so end users only need `node`,
// not a typescript toolchain, to run freecode.

// minimal ambient decl so this compiles without pulling in @types/node
declare const process: { argv: string[]; stdout: { write(s: string): void }; stderr: { write(s: string): void }; exit(n: number): never };

type DesignSystem = { name: string; desc: string; colors: string[] };
type Plugin = { name: string; desc: string; enabled: boolean };

const designSystems: DesignSystem[] = [
	{ name: "freecode rust", desc: "default - rust-orange accent on deep plum", colors: ["#d66c4a", "#120f1a"] },
	{ name: "claude coral", desc: "warm coral accent, claude.ai-style", colors: ["#d97757", "#1a1a1a"] },
	{ name: "midnight mint", desc: "cool mint accent on near-black", colors: ["#6ee7b7", "#0b0f0e"] },
	{ name: "sunrise", desc: "amber + pink gradient feel", colors: ["#f5a623", "#201018"] },
];

const plugins: Plugin[] = [
	{ name: "git-status", desc: "shows branch + dirty state in the status bar", enabled: true },
	{ name: "lint-on-save", desc: "stub hook for running a linter after edits", enabled: false },
	{ name: "voice-replies", desc: "speak agent replies aloud via the python/espeak sidecar", enabled: true },
];

function main() {
	const cmd = process.argv[2];
	if (cmd === "design-systems") {
		process.stdout.write(JSON.stringify(designSystems));
	} else if (cmd === "plugins") {
		process.stdout.write(JSON.stringify(plugins));
	} else {
		process.stderr.write("usage: menu.js <design-systems|plugins>\n");
		process.exit(1);
	}
}

main();
