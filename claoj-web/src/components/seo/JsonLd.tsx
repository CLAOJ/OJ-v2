/**
 * Base JsonLd Component
 * Injects JSON-LD structured data into the page
 */

interface JsonLdObj {
  '@context': string;
  '@type': string;
  [key: string]: unknown;
}

interface JsonLdProps {
  data: JsonLdObj;
}

// JSON.stringify leaves '<' literal, so a '</script>' inside any string would end
// the inline script and inject markup. Escape at the sink so every caller is safe.
const escapeForScript = (json: string) =>
  json.replace(/</g, '\\u003c').replace(/>/g, '\\u003e').replace(/&/g, '\\u0026')
    .replace(/\u2028/g, '\\u2028').replace(/\u2029/g, '\\u2029');

export default function JsonLd({ data }: JsonLdProps) {
  return (
    <script
      type="application/ld+json"
      dangerouslySetInnerHTML={{ __html: escapeForScript(JSON.stringify(data)) }}
    />
  );
}
