import { useQueryClient } from "@tanstack/react-query";
import { Component, type ErrorInfo, type ReactNode } from "react";
import type { HomeBlock } from "../../api/home";
import { BlockError, blockQueryKey } from "./BlockFrame";

type Props = { block: HomeBlock; onReset: () => void; children: ReactNode };
type State = { error: Error | null };

/**
 * Error boundary around ONE block. If a block throws while rendering (say its endpoint returns
 * a shape the component doesn't expect), React unmounts only this subtree and shows the
 * fallback; the other blocks and the page stay up. Without it, one bad block would take the
 * whole homepage down to the router's error page.
 */
class Boundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: unknown): State {
    return { error: error instanceof Error ? error : new Error(String(error)) };
  }

  componentDidCatch(error: unknown, info: ErrorInfo) {
    console.error(`[home] block "${this.props.block.id}" crashed`, error, info.componentStack);
  }

  render() {
    const { error } = this.state;
    if (!error) return this.props.children;
    return (
      <div className="mx-auto max-w-shell px-4 py-6">
        <BlockError
          title={this.props.block.title}
          message="Something went wrong while showing it"
          onRetry={() => {
            this.props.onReset();
            this.setState({ error: null });
          }}
        />
      </div>
    );
  }
}

/** Boundary whose "Try again" also drops the block's cached data, so it is fetched afresh. */
export function BlockBoundary({ block, children }: { block: HomeBlock; children: ReactNode }) {
  const qc = useQueryClient();
  return (
    <Boundary block={block} onReset={() => qc.removeQueries({ queryKey: blockQueryKey(block) })}>
      {children}
    </Boundary>
  );
}
