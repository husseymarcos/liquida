// Oxlint JS plugin: UI colours and shadows come from the design system
// (resources/js/components/system.tsx, resources/css/system.css, the Tailwind
// tokens in resources/css/app.css), never from literals in pages.

const RAW_COLOR = /#[0-9a-f]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab)\(/i;
const ARBITRARY_SHADOW = /\bshadow-\[/;

function check(context, node, text) {
    if (RAW_COLOR.test(text)) {
        context.report({
            node,
            message:
                'Raw colour outside the design system. Use a token (text-fg, bg-base, var(--color-accent), var(--ds-…)) or a component from components/system.tsx.',
        });
    } else if (ARBITRARY_SHADOW.test(text)) {
        context.report({
            node,
            message:
                'Arbitrary shadow outside the design system. Use a ring token or a var(--ds-shadow-…) from system.css.',
        });
    }
}

const noRawStyles = {
    meta: { type: 'problem', docs: { description: 'Keep colours and shadows inside the design system.' } },
    create(context) {
        return {
            Literal(node) {
                if (typeof node.value === 'string') check(context, node, node.value);
            },
            TemplateElement(node) {
                check(context, node, node.value.raw);
            },
        };
    },
};

export default {
    meta: { name: 'design-system' },
    rules: { 'no-raw-styles': noRawStyles },
};
