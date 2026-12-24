import { isValidElement, type ReactNode } from 'react';
import ReactMarkdown, { type Components } from 'react-markdown';
import remarkGfm from 'remark-gfm';
import type { PlanSection } from '@visual-coordinator/contracts';
import { cn } from 'cn';
import { MermaidDiagram } from './MermaidDiagram';

function nodeToText(node: ReactNode): string {
  if (typeof node === 'string' || typeof node === 'number') return String(node);
  if (Array.isArray(node)) return node.map(nodeToText).join('');
  if (isValidElement<{ children?: ReactNode }>(node)) return nodeToText(node.props.children);
  return '';
}

function hasMermaidLanguage(className: string | undefined): boolean {
  return Boolean(className && /(?:^|\s)language-mermaid(?:\s|$)/.test(className));
}

function buildMarkdownComponents(revision: number): Components {
  return {
    h1: ({ children }) => (
      <h1 className="mt-6 mb-2 text-xl font-medium tracking-tight first:mt-0">{children}</h1>
    ),
    h2: ({ children }) => (
      <h2 className="mt-6 mb-2 text-lg font-medium tracking-tight first:mt-0">{children}</h2>
    ),
    h3: ({ children }) => (
      <h3 className="mt-5 mb-2 text-base font-medium tracking-tight first:mt-0">{children}</h3>
    ),
    h4: ({ children }) => (
      <h4 className="mt-4 mb-1.5 text-sm font-medium tracking-tight first:mt-0">{children}</h4>
    ),
    h5: ({ children }) => (
      <h5 className="mt-4 mb-1.5 text-xs font-medium tracking-tight first:mt-0">{children}</h5>
    ),
    h6: ({ children }) => (
      <h6 className="mt-4 mb-1.5 text-xs font-medium tracking-tight text-muted-foreground first:mt-0">
        {children}
      </h6>
    ),
    p: ({ children }) => (
      <p className="my-3 text-sm leading-relaxed first:mt-0 last:mb-0">{children}</p>
    ),
    a: ({ href, children }) => (
      <a
        href={href}
        className="font-medium text-primary underline underline-offset-4 hover:text-primary/80"
      >
        {children}
      </a>
    ),
    ul: ({ className, children }) => {
      const isTaskList = Boolean(className?.includes('contains-task-list'));
      return (
        <ul
          className={cn(
            'my-3 space-y-1 pl-6 text-sm leading-relaxed',
            isTaskList ? 'list-none pl-0' : 'list-disc marker:text-muted-foreground',
          )}
        >
          {children}
        </ul>
      );
    },
    ol: ({ children }) => (
      <ol className="my-3 list-decimal space-y-1 pl-6 text-sm leading-relaxed marker:text-muted-foreground">
        {children}
      </ol>
    ),
    li: ({ className, children }) => (
      <li
        className={cn(
          'pl-0.5 marker:text-muted-foreground',
          className?.includes('task-list-item') && 'list-none',
        )}
      >
        {children}
      </li>
    ),
    input: ({ type, checked }) => {
      if (type !== 'checkbox') return null;
      return (
        <input
          type="checkbox"
          checked={Boolean(checked)}
          readOnly
          disabled
          className="mr-2 size-3.5 translate-y-0.5 rounded border-input align-middle accent-foreground"
        />
      );
    },
    blockquote: ({ children }) => (
      <blockquote className="my-4 border-l-2 border-border pl-4 text-sm text-muted-foreground italic">
        {children}
      </blockquote>
    ),
    hr: () => <hr className="my-6 border-border" />,
    strong: ({ children }) => <strong className="font-medium text-foreground">{children}</strong>,
    table: ({ children }) => (
      <div className="my-4 overflow-x-auto rounded-lg border border-border">
        <table className="w-full border-collapse text-left text-sm">{children}</table>
      </div>
    ),
    thead: ({ children }) => <thead className="bg-muted/60">{children}</thead>,
    tbody: ({ children }) => <tbody>{children}</tbody>,
    tr: ({ children }) => <tr className="border-b border-border last:border-b-0">{children}</tr>,
    th: ({ children }) => (
      <th className="px-3 py-2 text-xs font-medium text-muted-foreground">{children}</th>
    ),
    td: ({ children }) => <td className="px-3 py-2 align-top text-sm">{children}</td>,
    img: ({ src, alt }) => (
      <img
        src={src}
        alt={alt ?? ''}
        loading="lazy"
        className="my-4 h-auto max-w-full rounded-lg border border-border"
      />
    ),
    pre: ({ children }) => {
      if (
        isValidElement<{ className?: string; children?: ReactNode }>(children) &&
        hasMermaidLanguage(children.props.className)
      ) {
        return (
          <MermaidDiagram
            source={nodeToText(children.props.children).replace(/\n$/, '')}
            revision={revision}
          />
        );
      }
      return (
        <pre className="my-4 overflow-x-auto rounded-lg border border-border bg-muted p-3 font-mono text-xs leading-relaxed text-foreground">
          {children}
        </pre>
      );
    },
    code: ({ className, children }) => {
      if (hasMermaidLanguage(className)) {
        return (
          <MermaidDiagram source={nodeToText(children).replace(/\n$/, '')} revision={revision} />
        );
      }
      if (className?.includes('language-')) {
        return <code className={cn('font-mono text-xs', className)}>{children}</code>;
      }
      return (
        <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[0.85em] text-foreground">
          {children}
        </code>
      );
    },
  };
}

const HEADING_CLASS: Record<number, string> = {
  1: 'mt-6 mb-2 text-xl font-medium tracking-tight first:mt-0',
  2: 'mt-5 mb-2 text-base font-medium tracking-tight first:mt-0',
  3: 'mt-4 mb-1.5 text-sm font-semibold tracking-tight first:mt-0',
  4: 'mt-4 mb-1.5 text-sm font-medium tracking-tight first:mt-0',
  5: 'mt-3 mb-1 text-xs font-medium tracking-tight first:mt-0',
  6: 'mt-3 mb-1 text-xs font-medium tracking-tight text-muted-foreground first:mt-0',
};

type SectionHeadingTag = 'h2' | 'h3' | 'h4' | 'h5' | 'h6';

function sectionHeadingTag(level: number): SectionHeadingTag {
  const tagNumber = Math.min(Math.max(level + 1, 2), 6);
  return `h${tagNumber}` as SectionHeadingTag;
}

interface MarkdownDocumentProps {
  sections: PlanSection[];
  revision: number;
}

export function MarkdownDocument({ sections, revision }: MarkdownDocumentProps) {
  const components = buildMarkdownComponents(revision);

  return (
    <div className="max-w-none text-foreground">
      {sections.map((section) => {
        const hasHeading = section.level > 0 && section.heading.trim().length > 0;
        const Heading = sectionHeadingTag(section.level);
        const headingClass = HEADING_CLASS[Math.min(Math.max(section.level, 1), 6)];

        return (
          <section
            key={section.id}
            id={section.id}
            data-section-id={section.id}
            data-section-heading={section.heading}
            aria-labelledby={hasHeading ? `${section.id}-heading` : undefined}
            className="scroll-mt-4 pb-7 last:pb-0"
          >
            {hasHeading && (
              <Heading id={`${section.id}-heading`} className={cn('scroll-mt-4', headingClass)}>
                {section.heading}
              </Heading>
            )}
            {section.body_markdown.trim().length > 0 && (
              <ReactMarkdown remarkPlugins={[remarkGfm]} skipHtml components={components}>
                {section.body_markdown}
              </ReactMarkdown>
            )}
          </section>
        );
      })}
    </div>
  );
}
