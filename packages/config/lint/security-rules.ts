import { defineRule } from "@oxlint/plugins";
import type { Context, ESTree } from "@oxlint/plugins";

const filesSchema = [
  {
    type: "object",
    properties: { files: { type: "array", items: { type: "string" } } },
    additionalProperties: false,
  },
] as const;

function optionField(context: Context, key: string): unknown {
  const [first] = context.options;

  if (typeof first !== "object" || first === null || Array.isArray(first)) {
    return undefined;
  }

  return first[key];
}

function allowedFiles(context: Context): string[] {
  const files = optionField(context, "files");

  return Array.isArray(files) ? files.filter((file) => typeof file === "string") : [];
}

function literalAttributeValue(attribute: ESTree.JSXAttribute): string | null {
  const { value } = attribute;

  if (value?.type === "Literal" && typeof value.value === "string") {
    return value.value;
  }

  if (
    value?.type === "JSXExpressionContainer" &&
    value.expression.type === "Literal" &&
    typeof value.expression.value === "string"
  ) {
    return value.expression.value;
  }

  return null;
}

function attributeName(attribute: ESTree.JSXAttribute | ESTree.JSXSpreadAttribute): string | null {
  if (attribute.type === "JSXAttribute" && attribute.name.type === "JSXIdentifier") {
    return attribute.name.name;
  }

  return null;
}

const noDangerousHtml = defineRule({
  meta: {
    type: "problem",
    docs: { description: "Forbid dangerouslySetInnerHTML; render untrusted text as text." },
  },
  create(context) {
    return {
      JSXAttribute(node) {
        if (node.name.type === "JSXIdentifier" && node.name.name === "dangerouslySetInnerHTML") {
          context.report({ node, message: "dangerouslySetInnerHTML is not allowed." });
        }
      },
      Property(node) {
        const { key } = node;
        const named =
          (key.type === "Identifier" && key.name === "dangerouslySetInnerHTML") ||
          (key.type === "Literal" && key.value === "dangerouslySetInnerHTML");

        if (named) {
          context.report({ node, message: "dangerouslySetInnerHTML is not allowed." });
        }
      },
    };
  },
});

function createSafeIframe(projectPath: (context: Context) => string) {
  return defineRule({
    meta: {
      type: "problem",
      docs: {
        description:
          "Require a literal sandbox without allow-scripts on iframes, and srcDoc only in the allowed files.",
      },
      schema: filesSchema,
    },
    create(context) {
      const srcDocAllowed = allowedFiles(context).includes(projectPath(context));

      return {
        JSXOpeningElement(node) {
          if (node.name.type !== "JSXIdentifier" || node.name.name !== "iframe") {
            return;
          }

          const sandbox = node.attributes.find(
            (attribute) => attributeName(attribute) === "sandbox",
          );
          const sandboxValue =
            sandbox?.type === "JSXAttribute" ? literalAttributeValue(sandbox) : null;

          if (sandboxValue === null) {
            context.report({ node, message: "iframe needs a literal sandbox attribute." });
          } else if (sandboxValue.split(/\s+/u).includes("allow-scripts")) {
            context.report({ node, message: "iframe sandbox must never include allow-scripts." });
          }

          for (const attribute of node.attributes) {
            if (attribute.type === "JSXSpreadAttribute") {
              context.report({ node: attribute, message: "Do not spread props onto an iframe." });
            } else if (attributeName(attribute) === "srcDoc" && !srcDocAllowed) {
              context.report({
                node: attribute,
                message: "srcDoc is not allowed on iframes here.",
              });
            }
          }
        },
      };
    },
  });
}

function createNoContenteditable(projectPath: (context: Context) => string) {
  return defineRule({
    meta: {
      type: "problem",
      docs: { description: "Forbid contentEditable outside the allowed editor files." },
      schema: filesSchema,
    },
    create(context) {
      if (allowedFiles(context).includes(projectPath(context))) {
        return {};
      }

      const report = (node: ESTree.Node) => {
        context.report({ node, message: "contentEditable is not allowed here." });
      };

      return {
        JSXAttribute(node) {
          if (
            node.name.type === "JSXIdentifier" &&
            node.name.name.toLowerCase() === "contenteditable"
          ) {
            report(node);
          }
        },
        MemberExpression(node) {
          if (node.property.type === "Identifier" && node.property.name === "contentEditable") {
            report(node);
          }
        },
      };
    },
  });
}

export function createSecurityRules(projectPath: (context: Context) => string) {
  return {
    "no-dangerous-html": noDangerousHtml,
    "safe-iframe": createSafeIframe(projectPath),
    "no-contenteditable": createNoContenteditable(projectPath),
  };
}
