// Browsers without color-mix() (Chrome before 111, so every Windows 7 and 8) get the
// fallback Tailwind writes for `bg-warning/10`: the colour at full strength, which hides
// the text on it. Our colours are `hsl(var(--x))`, so the same alpha can be written there.
const MIX = /^color-mix\(in oklab,\s*hsl\(var\((--[\w-]+)\)\)\s*([\d.]+%),\s*transparent\)$/;

module.exports = () => ({
    postcssPlugin: 'alpha-fallback',
    OnceExit(root) {
        root.walkAtRules('supports', (at) => {
            if (!at.params.includes('color-mix')) return;
            const plain = at.clone();
            plain.walkDecls((d) => {
                const m = MIX.exec(d.value);
                if (m) d.value = `hsl(var(${m[1]}) / ${m[2]})`;
                else d.remove();
            });
            plain.walkRules((rule) => { if (!rule.nodes.length) rule.remove(); });
            // Between the solid colour and the mixed one, which both stay.
            at.before(plain.nodes);
        });
    },
});
module.exports.postcss = true;
