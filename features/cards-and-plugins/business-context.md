# Business context

- Learners need more than plain text: formulas for maths, code for
  programming, gaps for language sentences, pronunciation for vocabulary.
- Plugins are blocks with typed parameters, not HTML: the server can validate
  them, they cannot inject markup, and the same document renders on any client.
- The editor offers only plugins the user installed from the registry, but
  documents are validated against every available plugin, so copied decks keep
  working even if the new owner did not install a plugin.
- Plain-text projections (`title`, `content`) are kept for search and lists.
- The math `speak` parameter stays in the format so older decks remain valid;
  nothing reads it.
- Photos are re-encoded server-side (JPEG/PNG, ≤ 1600 px, metadata stripped)
  and count against the library quota.
- Limits per side: 40 blocks, 200 nodes, 5000 characters of text, 32 KB
  encoded.
