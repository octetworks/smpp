# smpp

A fast SMPP v3.4 and v5.0 codec for Go.

**Zero-copy decoding. Decoded fields borrow the received buffer; encoding writes into yours.**

Encode directly into your buffer. Decode strings, short messages and TLV values directly from the received packet
without copying them.

- **33 PDU types**, including SMPP v5.0 broadcast commands.
- **Typed constructors** with command status, sequence number and body.
- **Reusable output buffers** for encoding and **caller-owned PDUs** for decoding; the hot path allocates nothing when
  storage is reused.
- **Standard library only** at runtime. `testify/require` is used in tests.
- **Codec round-trip tests, fuzz tests and allocation checks.**

The package handles PDU serialization. Your application owns connections, session state, delivery logic and pools.

## Benchmarks

Measured on **AMD Ryzen 7 9800X3D**, **linux/amd64**, **Go 1.27.0**, with `GOMAXPROCS=16`. Values below are the median
of nine runs.

| Operation                                     | ns/op     | B/op    | allocs/op |
|-----------------------------------------------|-----------|---------|-----------|
| Encode `submit_sm` into a reused buffer       | **22.19** | **0**   | **0**     |
| Encode a header                               | **0.862** | **0**   | **0**     |
| Decode `submit_sm` into a reused PDU          | **50.68** | **0**   | **0**     |
| Decode `submit_sm` with a fresh PDU per frame | **85.54** | **208** | **2**     |

The fixture is a **195-byte PDU**: a 140-byte short message, source and destination addresses, and one TLV with a
two-byte value. The encoder and decode buffers are preallocated outside the measured loop. The reused-PDU decode row
takes the PDU from the caller and allocates nothing; the fresh-PDU row allocates the PDU and its TLV list. These
are in-memory codec measurements, excluding network I/O and application work.

Reproduce the measurements:

```sh
go test -run '^$' -bench . -benchmem -count=9 ./...
```

See the [encoder benchmarks](encoder_bench_test.go) and [decoder benchmarks](decoder_bench_test.go) for the exact
fixtures.

### Where the allocations went

Every `Encode<Command>` writes the header and body into the buffer you pass in, which must be at least
`Header.CommandLength` bytes long. There is no intermediate body buffer, no returned slice and no second copy of the
encoded body.

Each `Decode<Command>` writes into the caller-owned PDU. A reused PDU does not allocate while its optional-parameter and
address-list capacity is sufficient; only growing that storage or allocating a fresh PDU allocates. Encoding still
copies source fields into the output packet; with a reused output buffer it allocates nothing.

## Install

Requires **Go 1.27 or newer**.

```sh
go get github.com/octetworks/smpp
```

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/octetworks/smpp"
)

func main() {
	encoder := smpp.NewEncoder(smpp.V34)
	decoder := smpp.NewDecoder(smpp.V34)

	requestBody := smpp.SubmitSmBody{
		SourceAddr:      "12345",
		DestinationAddr: "79991234567",
		DataCoding:      smpp.DataCodingIA5,
		ShortMessage:    []byte("hello"),
	}
	requestBody.OptionalParameters = smpp.OptionalParameters{
		{Tag: smpp.UserMessageReferenceTLV, Value: []byte{0, 42}},
	}
	request := smpp.NewSubmitSmPDU(smpp.EsmeROK, 1, requestBody)

	buffer := make([]byte, request.Header.CommandLength)
	if err := encoder.EncodeSubmitSm(buffer, request); err != nil {
		log.Fatal(err)
	}

	var header smpp.Header
	if err := decoder.DecodeHeader(&header, buffer); err != nil {
		log.Fatal(err)
	}

	// The PDU type must match the command in the header.
	var decoded smpp.SubmitSmPDU
	if err := decoder.DecodeSubmitSm(&decoded, header, buffer); err != nil {
		log.Fatal(err)
	}

	message := decoded.Body
	fmt.Printf("sequence=%d message=%q\n", header.SequenceNumber, message.ShortMessage)
}
```

Constructors follow `New<Command>PDU(commandStatus, sequenceNumber, body)`. They initialize the command ID
automatically, compute the frame length and store the body by value. Slice contents are shared, as with ordinary Go
struct assignment.

Use `EsmeROK` for requests and successful responses. For a reply, pass the original request's sequence number.
`Header.CommandLength` holds the complete encoded size, including the header and TLVs, without encoding.
Constructed error responses have a length of 16 bytes. Header fields are exported and can be read directly:
`CommandLength`, `CommandID`, `CommandStatus` and `SequenceNumber`.

`Header.CommandLength` is set by a PDU constructor and filled from the received frame by `DecodeHeader`.
`Encode<Command>` writes it into the frame as is and never recomputes it, so the body must be final at that point.
Changing body fields or TLVs after the constructor does not update the length, and the resulting frame has a
`command_length` that no longer matches its size. That is by design: the length belongs to the frame the PDU was built
for, not to whatever the body became later.

## API

| API                                                                                     | Purpose                                                    |
|-----------------------------------------------------------------------------------------|------------------------------------------------------------|
| New<Command>PDU(commandStatus, sequenceNumber uint32, body <Command>Body) *<Command>PDU | Build a PDU and its frame length.                          |
| PDU.Header Header                                                                       | Access the PDU header.                                     |
| PDU.Body <Command>Body                                                                  | Access the concrete PDU body.                              |
| NewEncoder(v Version) *Encoder                                                          | Create an encoder for V34 or V50.                          |
| Encoder.Encode<Command>(dst []byte, pdu *<Command>PDU) error                            | Write a PDU frame into a caller-owned buffer.              |
| Encoder.EncodeHeader(dst []byte, header Header)                                         | Write the header into a caller-owned buffer.               |
| NewDecoder(v Version) *Decoder                                                          | Create a decoder for V34 or V50.                           |
| Decoder.DecodeHeader(dst *Header, src []byte) error                                     | Read the first 16 bytes into dst.                          |
| Decoder.Decode<Command>(dst *<Command>PDU, header Header, src []byte) error             | Decode a frame into a concrete PDU.                        |
| Header.CommandLength uint32                                                             | Read the encoded frame size.                               |
| Header.CommandID uint32                                                                 | Read the command identifier.                               |
| Header.CommandStatus uint32                                                             | Read the command status code.                              |
| Header.SequenceNumber uint32                                                            | Read the sequence number.                                  |
| Header.IsErrorResponse() bool                                                           | Report a response PDU with a non-zero status.              |
| Version.SupportsCommand(commandID uint32) bool                                          | Report whether the version implements the command.         |
| Version.Uint8() uint8                                                                   | Read the version as the one-octet interface_version value. |

For incoming traffic, read the header to learn `CommandLength`, collect exactly that many bytes and dispatch on
`Header.CommandID` in a switch. Each case calls the matching `Decode<Command>` with a reused `*<Command>PDU`, the
header and the frame. PDUs are the pooling unit: a pooled PDU with enough TLV and address capacity adds no allocation;
key the pool by `Header.CommandID`. The header is a separate field on the PDU and is not part of the body.

Select `V34` or `V50` when creating a codec. Each version implements its own command set; check a command with
`version.SupportsCommand(commandID)`, which reports whether that version encodes and decodes the PDU.

## Buffer ownership

Zero-copy decoding makes the input buffer part of the decoded body's lifetime.

1. Keep the input buffer **unchanged** while any decoded string, short message or TLV value is still in use. Strings
   borrow storage through `unsafe.String`.
2. Return the input buffer to its pool only after consumers have finished with every borrowed field. Copy fields that
   need to live longer.
3. Re-encode a decoded PDU into a **separate output buffer** with the matching `Encode<Command>`. The output must not
   overlap borrowed input fields.
4. Return an encoded buffer to its pool only after the writer has finished using it, including any asynchronous send.

A pooled PDU does not need a manual reset before `Decode<Command>`: every decoded field is overwritten and the optional
parameter list is truncated.

Codec instances hold no per-packet state and can be shared between goroutines when their command maps remain unchanged.
Each concurrent operation needs its own mutable PDU and output storage.

## Wire behavior

- Responses with a nonzero command status are encoded as a **16-byte header**. For such frames the decoder skips the
  mandatory body fields but still decodes optional parameters (TLVs), which may carry the error details.
- TLV order, duplicate tags and unknown tag values are preserved. The encoder derives the wire length from `len(Value)`;
  the decoder populates `OptionalParameter.Length` from the packet.
- `sm_length` is decoded into `SmLength`; `Encode<Command>` derives it from `len(ShortMessage)`.
- `command_length` defines the frame: a shorter `src` returns `io.ErrUnexpectedEOF`, while bytes beyond the frame are
  ignored. Invalid framing returns `ErrInvalidPDU`, and a command not supported by the version returns
  `ErrUnsupportedVersion`. Wrapped errors support `errors.Is`.
- C-Octet Strings are bounded by the per-field maximum from the specification: an oversized string, or a fixed-length
  field (`final_date`, `schedule_delivery_time`, `validity_period`) that is neither empty nor exactly 17 octets,
  returns `ErrInvalidPDU`.
- On a decoding error `Decode<Command>` returns the error; the caller-owned PDU may hold partially decoded fields, so
  discard or reset it.

This is a low-level codec. Callers supply valid field values and sizes, including C-octet strings without embedded NUL
bytes and lengths that fit the wire format. Character encoding and message segmentation belong to the application.
`DataCodingDefault` selects the SMSC default alphabet; it does not select UTF-8.

## Tests

The [codec round-trip suite](codec_e2e_test.go) covers all 33 PDU types across supported versions, populated bodies,
TLVs and error responses. Additional tests exercise fixed wire examples, truncated frames for every PDU type,
malformed TLVs and borrowed storage.

```sh
go test ./...
go vet ./...
go test -race ./...
go test -gcflags=all=-d=checkptr=2 ./...
go test -run '^$' -fuzz '^FuzzDecode$' -fuzztime=30s ./...
```

These checks exercise the codec locally. Interoperability testing against a live SMSC is still separate work.

## License

[Apache License 2.0](LICENSE).
