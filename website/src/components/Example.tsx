import CodeBlock from '@theme/CodeBlock';

// Renders one of the repo's example programs. The source is imported with
// raw-loader straight from examples/, so what the page shows is exactly what
// CI compiles: an example that stops building fails the build, not the reader.
export default function Example({path, source}: {path: string; source: string}) {
  return (
    <CodeBlock language="go" title={path} showLineNumbers>
      {source}
    </CodeBlock>
  );
}
