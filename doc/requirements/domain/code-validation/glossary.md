# Code Validation Glossary

Shared CAF terms are defined in the [Coding Agent Flow Domain Glossary](../glossary.md).

| Term | Meaning |
| --- | --- |
| Code Validation | The checks CAF runs on the content of a Target Project. |
| Link | A reference from a Target Project document to a file, an Anchor, or a URL. |
| Link Target | A project-relative path with an optional Anchor, such as `doc/guide.md#usage`, or a URL. |
| Local Link | A Link to a file or Anchor in the Target Project, such as `doc/guide.md#usage`. The Link Checker checks it in the file system. |
| External Link | A Link to an `http` or `https` URL on any host, including `localhost`, such as `https://exasol.com`. The External Link Checker checks it with an HTTP request. |
| Link Scope | The Links the Link Checker checks: Local Links (default), or Local Links and External Links. |
| Anchor | A heading ID in a Markdown document, referenced with `#`. |
| Broken Link | A Link whose target is missing or answers with an error status. A URL that answers `429 Too Many Requests` counts as reachable. |
| Broken Link Status | The status of a Broken Link, such as `File not found`, `Cannot find fragment`, or `Rejected status code: 404 Not Found`. |
| Link Checker | The use case that checks the Local Links in a Target Project. |
| External Link Checker | The use case that checks the Local Links and the External Links of a Target Project on request. |
| Changed File | A file that the current branch changes compared with the default branch, committed or not, or a new file. |
| Protected Git Attribute | A git attribute that forbids manual changes of a file, such as `linguist-generated`. |
| Git Attributes Checker | The use case that reports each Changed File with a Protected Git Attribute. |
| GitAttributesValidation response | The immutable result of the Git Attributes Checker. `valid` is true when no Changed File has a Protected Git Attribute. `files` lists the Changed Files with a Protected Git Attribute. |
| LinkValidation response | The immutable result of the Link Checker and the External Link Checker. `valid` is true when all Links resolve. `brokenLinks` lists each Broken Link with source, line, target, and status. |
