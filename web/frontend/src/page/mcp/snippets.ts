import { apiBaseUrl } from '../../apiClient'

// the MCP endpoint (Streamable HTTP) on this server's own origin
export const mcpUrl = `${apiBaseUrl.replace(/\/+$/, '')}/mcp`

export type ClientId = 'claudeCode' | 'claudeDesktop' | 'cursor' | 'other'

export const clients: ClientId[] = ['claudeCode', 'claudeDesktop', 'cursor', 'other']

// the name the server is registered under in the clients
const serverName = 'artemis'

export function claudeCodeCommand(url: string, secret: string): string {
  return `claude mcp add --transport http ${serverName} ${url} --header "Authorization: Bearer ${secret}"`
}

// Claude Desktop talks to remote servers through the mcp-remote bridge; the
// header goes through an env variable so the space in it survives
export function claudeDesktopConfig(url: string, secret: string): string {
  const config = {
    mcpServers: {
      [serverName]: {
        command: 'npx',
        args: ['-y', 'mcp-remote', url, '--header', 'Authorization:${AUTH_HEADER}'],
        env: { AUTH_HEADER: `Bearer ${secret}` },
      },
    },
  }
  return JSON.stringify(config, null, 2)
}

export function cursorConfig(url: string, secret: string): string {
  const config = {
    mcpServers: {
      [serverName]: {
        url,
        headers: { Authorization: `Bearer ${secret}` },
      },
    },
  }
  return JSON.stringify(config, null, 2)
}

export function authHeader(secret: string): string {
  return `Authorization: Bearer ${secret}`
}
