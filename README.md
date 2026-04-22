# QR Code Generator

Small Go CLI to generate PNG QR codes from any text or URL.

## Requirements

- Go 1.26 or newer

## Run without installing

```bash
go run . -content "https://example.com"
```

This creates `qr.png` in the current directory.

## Options

```bash
go run . -content "https://example.com" -output my-qr.png -size 512 -level high
```

Available flags:

- `-content`: text or URL to encode in the QR
- `-output`: output PNG file path, default `qr.png`
- `-size`: image size in pixels, default `256`
- `-level`: error correction level: `low`, `medium`, `high`, `highest`

## Build a binary

```bash
go build -o qrcode-generate .
./qrcode-generate -content "https://example.com"
```
