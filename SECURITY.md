# Security

Things to know before you use Cenote:

- The database is not encrypted. Only your user can read the file, but so can any
  program that you run.
- Any agent that you connect can read every memory, and save new ones.
- A memory may hold text that an agent copied from an untrusted place. Agents are
  told not to follow orders found in memories, but no prompt can guarantee it.
  Review what they save: that is what the terminal interface is for.
- The database also keeps, for a year, a log of what agents searched and read.
- `cenote setup` edits the settings of the clients that you choose, and no others.
- Cenote itself makes no network connections.

To report a vulnerability, use **Report a vulnerability** in the Security tab of
the repository. Please do not open a public issue. Only the latest version
receives fixes.
