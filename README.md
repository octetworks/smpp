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
| Encode `submit_sm` into a reused buffer       | **22.48** | **0**   | **0**     |
| Encode a header                               | **0.680** | **0**   | **0**     |
| Decode `submit_sm` into a reused PDU          | **51.11** | **0**   | **0**     |
| Decode `submit_sm` with a fresh PDU per frame | **86.62** | **208** | **2**     |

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
automatically, compute the frame length and store the body as given by value. Body fields are never rewritten: the
derived wire fields (`sm_length`, `number_of_dests`, `no_unsuccess`) are written by `Encode<Command>` from the slices.
Slice contents are shared, as with ordinary Go struct assignment.

Use `EsmeROK` for requests and successful responses. For a reply, pass the original request's sequence number.
`Header.CommandLength` holds the complete encoded size, including the header and TLVs, without encoding.
Error responses omit the mandatory body fields, so their length covers the header and any TLVs. Header fields are
exported and can be read directly: `CommandLength`, `CommandID`, `CommandStatus` and `SequenceNumber`.

`Header.CommandLength` is set by a PDU constructor and filled from the received frame by `DecodeHeader`.
`Encode<Command>` writes it into the frame as is and never recomputes it, so the body must be final at that point.
Changing body fields or TLVs after the constructor does not update the length, and the resulting frame has a
`command_length` that no longer matches its size. That is by design: the length belongs to the frame the PDU was built
for, not to whatever the body became later.

## API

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

A pooled PDU does not need a manual reset before `Decode<Command>`: every decoded field is overwritten, and the optional
parameter list along with the `submit_multi` address lists are truncated with their entries cleared, so slots beyond
the decoded count never reference an earlier packet. The backing arrays are kept for reuse.

The PDU still borrows the packet it was just decoded from. While a decoded PDU sits in a pool, it keeps that packet
alive, so either keep the input buffer alive for as long as the PDU is pooled, or zero the PDU before returning it
(for example `*pdu = smpp.SubmitSmPDU{}`) so the borrowed references are released.

Codec instances hold no per-packet state and can be shared between goroutines when their command maps remain unchanged.
Each concurrent operation needs its own mutable PDU and output storage.

## Wire behavior

- Responses with a nonzero command status carry no mandatory body fields: the decoder skips them and the encoder
  omits them. Optional parameters (TLVs) are still decoded, counted in `command_length` and written, because operator
  SMSCs attach vendor-specific diagnostics to error responses even where the specification defines no body. An error
  response without TLVs is therefore encoded as a **16-byte header**.
- TLV order, duplicate tags and unknown tag values are preserved. The encoder derives the wire length from `len(Value)`;
  the decoder populates `OptionalParameter.Length` from the packet.
- `sm_length` is decoded into `SmLength`; `Encode<Command>` derives it from `len(ShortMessage)`.
- `command_length` defines the frame: a shorter `src` returns `io.ErrUnexpectedEOF`, while bytes beyond the frame are
  ignored. A malformed header, such as a `command_length` below the header size or a command that belongs to another
  typed method, returns `ErrMalformedHeader`; malformed body fields return `ErrMalformedBody`; a command not
  implemented by the version returns `ErrUnsupportedVersion`. Wrapped errors support `errors.Is`.
- C-Octet Strings are bounded by the per-field maximum from the specification: an oversized string, or a fixed-length
  field (`final_date`, `schedule_delivery_time`, `validity_period`) that is neither empty nor exactly 17 octets,
  returns `ErrMalformedBody`.
- On a decoding error `Decode<Command>` returns the error; the caller-owned PDU may hold partially decoded fields, so
  discard or reset it.

This is a low-level codec. Callers supply valid field values and sizes, including C-octet strings without embedded NUL
bytes and lengths that fit the wire format. Character encoding and message segmentation belong to the application.
`DataCodingDefault` selects the SMSC default alphabet; it does not select UTF-8.

## Tests

The [codec round-trip suite](codec_e2e_test.go) covers all 33 PDU types across supported versions, populated bodies,
TLVs and error responses, including error responses that carry vendor TLVs. Independent [wire fixtures](codec_wire_test.go)
for every PDU type pin exact bytes, command length, decoded fields and TLVs. Additional tests exercise truncated frames,
malformed TLVs and borrowed storage, and check that a reused PDU clears TLV and address-list slots beyond the decoded
count while decoding without allocations.

```sh
go test ./...
go vet ./...
go test -race ./...
go test -gcflags=all=-d=checkptr=2 ./...
SMPP_FUZZ=1 go test -run '^$' -fuzz '^FuzzDecode$' -fuzztime=30s ./...
```

These checks exercise the codec locally. Interoperability testing against a live SMSC is still separate work.

`FuzzDecode` is skipped unless `SMPP_FUZZ` is set, so ordinary test runs do not replay its seed corpus.

## License

[Apache License 2.0](LICENSE).
