import { BannersBlock } from "./blocks/BannersBlock";
import { GiftCardsBlock } from "./blocks/GiftCardsBlock";
import { BestsellersBlock, DealsBlock } from "./blocks/ProductRowBlocks";
import { ShortcutsBlock } from "./blocks/ShortcutsBlock";
import type { BlockRegistry } from "./registry";

/**
 * Block types this frontend can render. Keys match `type` in GET /api/home
 * (backend/internal/home/layout). Adding a block = a backend package + a component here +
 * one row in layout.blocks.
 */
export const blockRegistry: BlockRegistry = {
  banners: BannersBlock,
  shortcuts: ShortcutsBlock,
  deals: DealsBlock,
  bestsellers: BestsellersBlock,
  gift_cards: GiftCardsBlock,
};
