import type { TranslationKey } from '../../i18n/types'

export interface ToolGroup {
  title: TranslationKey
  tools: { name: string, description: TranslationKey }[]
}

// the tools the MCP server offers, for the reference on the page
export const toolGroups: ToolGroup[] = [
  {
    title: 'mcp.tools.groups.novels',
    tools: [
      { name: 'list_novels', description: 'mcp.tools.items.list_novels' },
      { name: 'get_novel_overview', description: 'mcp.tools.items.get_novel_overview' },
      { name: 'create_novel', description: 'mcp.tools.items.create_novel' },
      { name: 'update_novel', description: 'mcp.tools.items.update_novel' },
    ],
  },
  {
    title: 'mcp.tools.groups.manuscript',
    tools: [
      { name: 'get_manuscript', description: 'mcp.tools.items.get_manuscript' },
      { name: 'get_chapter', description: 'mcp.tools.items.get_chapter' },
      { name: 'create_volume', description: 'mcp.tools.items.create_volume' },
      { name: 'update_volume', description: 'mcp.tools.items.update_volume' },
      { name: 'delete_volume', description: 'mcp.tools.items.delete_volume' },
      { name: 'create_chapter', description: 'mcp.tools.items.create_chapter' },
      { name: 'update_chapter', description: 'mcp.tools.items.update_chapter' },
      { name: 'delete_chapter', description: 'mcp.tools.items.delete_chapter' },
      { name: 'reorder_manuscript', description: 'mcp.tools.items.reorder_manuscript' },
    ],
  },
  {
    title: 'mcp.tools.groups.notes',
    tools: [
      { name: 'list_notes', description: 'mcp.tools.items.list_notes' },
      { name: 'get_note', description: 'mcp.tools.items.get_note' },
      { name: 'create_note', description: 'mcp.tools.items.create_note' },
      { name: 'update_note', description: 'mcp.tools.items.update_note' },
      { name: 'delete_note', description: 'mcp.tools.items.delete_note' },
    ],
  },
  {
    title: 'mcp.tools.groups.characters',
    tools: [
      { name: 'list_characters', description: 'mcp.tools.items.list_characters' },
      { name: 'get_character', description: 'mcp.tools.items.get_character' },
      { name: 'create_characters', description: 'mcp.tools.items.create_characters' },
      { name: 'update_character', description: 'mcp.tools.items.update_character' },
      { name: 'delete_character', description: 'mcp.tools.items.delete_character' },
    ],
  },
  {
    title: 'mcp.tools.groups.outline',
    tools: [
      { name: 'get_outline', description: 'mcp.tools.items.get_outline' },
      { name: 'apply_outline_changes', description: 'mcp.tools.items.apply_outline_changes' },
    ],
  },
]

// the prompts, shown as slash commands in the clients
export const prompts: { name: string, description: TranslationKey }[] = [
  { name: 'plan_outline_from_notes', description: 'mcp.examples.prompts.plan_outline_from_notes' },
  { name: 'build_characters_from_notes', description: 'mcp.examples.prompts.build_characters_from_notes' },
  { name: 'check_consistency', description: 'mcp.examples.prompts.check_consistency' },
  { name: 'draft_chapter', description: 'mcp.examples.prompts.draft_chapter' },
  { name: 'revise_from_review', description: 'mcp.examples.prompts.revise_from_review' },
]
