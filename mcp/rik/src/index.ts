#!/usr/bin/env node
import { realpathSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import { RIKMCPServer } from './server.js';

async function main() {
  const server = new RIKMCPServer(process.argv.includes('--annual-only'));
  const success = await server.run();
  if (!success) {
    process.exit(1);
  }
}

// Only run if this is the main module
if (process.argv[1] && import.meta.url === pathToFileURL(realpathSync(process.argv[1])).href) {
  main().catch((error) => {
    // console.error('Failed to start RIK MCP Server:', error);
    process.exit(1);
  });
}

export { main };
