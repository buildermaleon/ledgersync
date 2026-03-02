# LedgerSync 🔄

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Ledger synchronization tool for banking systems**

</div>

## Overview

LedgerSync synchronizes ledger data between multiple banking systems. Converts between formats (JSON, SWIFT MT103, ISO 20022) while maintaining complete audit trail.

## Features

| Feature | Description |
|---------|-------------|
| 📥 **Multi-format Input** | JSON, SWIFT MT103, XML |
| 📤 **Multi-format Output** | JSON, SWIFT, ISO 20022 |
| 🔄 **Bidirectional Sync** | Two-way synchronization |
| 📊 **Audit Trail** | Complete transaction logging |
| 🏦 **Banking Standards** | SWIFT, ISO 20022 compliant |

## Installation

```bash
go install github.com/buildermaleon/ledgersync@latest
```

## Quick Start

```bash
# Convert JSON to SWIFT
ledgersync -i transactions.json -o output.xml -f swift

# Convert SWIFT to JSON
ledgersync -i swift_message.xml -o ledger.json

# Convert to ISO 20022
ledgersync -i input.json -o output.xml -f iso20022
```

## Usage

```
Flags:
  -i, --input string    Input file
  -o, --output string   Output file
  -f, --format string   Output format: json, swift, iso20022 (default: json)
```

## Supported Formats

### Input Formats
- **JSON**: Standard JSON ledger format
- **SWIFT MT103**: Single customer credit transfer
- **ISO 20022**: Financial XML standard

### Output Formats
- **JSON**: Easy integration with modern systems
- **SWIFT MT103**: International wire transfers
- **ISO 20022**: Regulatory reporting

## Example

Input (`transactions.json`):
```json
[
  {
    "date": "2026-03-01",
    "description": "Wire Transfer",
    "amount": 10000.00,
    "currency": "USD",
    "debit_credit": "debit",
    "reference": "TX001"
  }
]
```

Output:
```bash
$ ledgersync -i transactions.json -o output.xml -f swift
```

## Architecture

```
ledgersync/
├── main.go           # CLI entry point
├── parser/           # Format parsers
├── converter/        # Format converters
├── audit/           # Audit trail
└── validators/      # Data validation
```

## Use Cases

1. **Bank Integration**: Connect legacy core banking to modern APIs
2. **Regulatory Reporting**: Convert to ISO 20022 for compliance
3. **Reconciliation**: Match transactions across systems
4. **Migration**: Move data between platforms

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
