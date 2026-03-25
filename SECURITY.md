# Security Policy

## Reporting Security Vulnerabilities

If you discover a security vulnerability in pqx, please report it responsibly.

### How to Report

1. **DO NOT** create a public GitHub issue for security vulnerabilities
2. Email the maintainer directly at: contact@jetiaime.com
3. Include in your report:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Any suggested fixes (optional)

### Response Timeline

- Acknowledgment: Within 48 hours
- Initial assessment: Within 7 days
- Resolution: Timeline varies based on complexity

## Security Considerations

pqx is a read-only Parquet file inspection tool. It only:
- Reads Parquet files
- Parses metadata
- Displays file structure information

### What pqx does NOT do

- Execute arbitrary code from Parquet files
- Write or modify files
- Connect to external servers (except for version checking when you explicitly request it)
- Process data content (only metadata and structure)

## Scope

This security policy applies to:
- The pqx CLI tool
- All official releases
- The default branch (`main`)

## Thanks

Thank you for helping keep pqx and its users safe!