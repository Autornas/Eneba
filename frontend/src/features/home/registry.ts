import type { ComponentType } from "react";
import type { HomeBlock } from "../../api/home";

/** Every block component gets its layout entry; `band` alternates the section background. */
export type BlockProps = { block: HomeBlock; band: boolean };
export type BlockComponent = ComponentType<BlockProps>;

/** Block type (from the API) -> the component that renders it. */
export type BlockRegistry = Readonly<Record<string, BlockComponent>>;

export type ResolvedBlock = { block: HomeBlock; Component: BlockComponent };

/**
 * Pairs each layout entry with its component, in the order the API sent them.
 *
 * A type this build doesn't know (the backend shipped a new block before the frontend) is
 * skipped with a console warning, not a crash: the rest of the homepage still renders.
 * Only the registry's own keys count, so a type like "constructor" or "toString" can't pick up
 * something from Object.prototype.
 */
export function resolveBlocks(
  blocks: readonly HomeBlock[],
  registry: BlockRegistry,
  warn: (message: string) => void = console.warn,
): ResolvedBlock[] {
  const out: ResolvedBlock[] = [];
  for (const block of blocks) {
    const Component = Object.prototype.hasOwnProperty.call(registry, block.type) ? registry[block.type] : undefined;
    if (!Component) {
      warn(`[home] skipping block "${block.id}": unknown type "${block.type}"`);
      continue;
    }
    out.push({ block, Component });
  }
  return out;
}
