// The search of the site as a tool for agents in the browser: https://webmachinelearning.github.io/webmcp/
(() => {
  const name = 'search_rime_docs';
  const description = 'Search the docs of rime, UI components for Go desktop apps. Returns passages as Markdown, with code.';
  const inputSchema = { type: 'object', properties: { query: { type: 'string', description: 'One or two keywords, such as "sort table". A whole question finds nothing.' } }, required: ['query'] };
  const execute = async ({ query }) => {
    const answer = await fetch('/.well-known/search?q=' + encodeURIComponent(query));
    if (!answer.ok) throw new Error('The search answered ' + answer.status);
    return answer.text();
  };
  // Chrome has the tools of an older draft, on document.modelContext.
  if (window.toolManager) toolManager.registerTool({ name, naturalLanguageProperties: { description, inputSchema, outputSchema: { type: 'string' } }, execute });
  else document.modelContext?.registerTool({ name, description, inputSchema, execute });
})();
