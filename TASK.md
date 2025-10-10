# PDF Imposition CLI Tool - Implementation Task List

## Project Overview
Create a Go CLI tool that takes a PDF document and imposes it for bookbinding by rearranging pages in the correct order for folding and cutting. The tool will include comprehensive telemetry using OpenTelemetry.

## Key Requirements
- Accept PDF input file
- Generate imposed PDF suitable for bookbinding
- Support different imposition schemes (2-up, 4-up, 8-up, 16-up)
- Include OpenTelemetry for observability
- Follow Go best practices
- Clean, maintainable code architecture
- Comprehensive error handling and validation

## Technology Stack

### Core Libraries
- **CLI Framework**: `github.com/spf13/cobra` - Industry standard for Go CLI applications
- **Configuration**: `github.com/spf13/viper` - Configuration management with multiple sources
- **PDF Processing**: `github.com/pdfcpu/pdfcpu` - Pure Go PDF processing library
- **Logging**: `github.com/sirupsen/logrus` or `slog` (Go 1.21+) - Structured logging

### OpenTelemetry Stack
- **Core**: `go.opentelemetry.io/otel` - OpenTelemetry Go SDK
- **Tracing**: `go.opentelemetry.io/otel/trace` - Distributed tracing
- **Metrics**: `go.opentelemetry.io/otel/metric` - Application metrics
- **OTLP Exporters**: 
  - `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` - OTLP HTTP trace exporter
  - `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` - OTLP gRPC trace exporter
  - `go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp` - OTLP HTTP metric exporter
  - `go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc` - OTLP gRPC metric exporter
- **Development Exporters**:
  - `go.opentelemetry.io/otel/exporters/stdout/stdouttrace` - Console trace output for development
  - `go.opentelemetry.io/otel/exporters/stdout/stdoutmetric` - Console metric output for development

### Development Tools
- **Testing**: Built-in `testing` package + `github.com/stretchr/testify`
- **Linting**: `golangci-lint`
- **Build**: Standard Go toolchain with Makefiles

## Project Structure

```
imposition-cli/
├── cmd/
│   ├── root.go              # Root command and global flags
│   ├── impose.go            # Main impose command
│   └── version.go           # Version command
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── imposition/
│   │   ├── imposer.go       # Core imposition logic
│   │   ├── schemes.go       # Imposition scheme definitions
│   │   ├── calculator.go    # Page calculation utilities
│   │   ├── signature.go     # Signature management and splitting
│   │   └── planner.go       # Multi-signature planning logic
│   ├── pdf/
│   │   ├── processor.go     # PDF processing operations
│   │   ├── validator.go     # PDF validation
│   │   └── merger.go        # PDF merging for multi-signature output
│   ├── telemetry/
│   │   ├── tracer.go        # OpenTelemetry tracing setup
│   │   ├── metrics.go       # Metrics collection
│   │   ├── logger.go        # Structured logging
│   │   ├── otlp.go          # OTLP exporter configuration
│   │   └── config.go        # Telemetry configuration and auto-detection
│   └── errors/
│       └── errors.go        # Custom error types
├── pkg/
│   └── imposition/          # Public API (if needed for library use)
├── test/
│   ├── fixtures/            # Test PDF files
│   └── integration/         # Integration tests
├── docs/
│   ├── README.md
│   ├── USAGE.md
│   └── examples/
├── scripts/
│   └── build.sh            # Build scripts
├── .golangci.yml           # Linter configuration
├── go.mod
├── go.sum
├── Makefile
└── main.go                 # Application entry point
```

## Signature Planning Strategy

### Signature Size Determination
For a 200-page book, the tool will automatically determine the optimal signature strategy:

1. **Auto Mode (Default)**:
   - Analyze total page count
   - Consider binding method and paper thickness
   - Default to 16-page signatures for books >64 pages
   - Suggest 8-page signatures for thicker paper or saddle-stitched binding
   - Use 32-page signatures only for thin paper and perfect binding

2. **Example: 200-page book**:
   - With 16-page signatures: 13 signatures (12 full + 1 with 8 pages + blanks)
   - With 8-page signatures: 25 signatures (all full)
   - Output can be: separate PDFs per signature, or single PDF with clear signature breaks

3. **Signature Identification**:
   - Optional signature marks/numbers for print shop identification
   - Consistent folding guides across signatures
   - Page numbering coordination across signature boundaries

### Output Modes for Multi-Signature Books

1. **Separate Files Mode** (`--output-type separate`):
   ```
   output-dir/
   ├── sig-001.pdf    # Pages 1-16 imposed
   ├── sig-002.pdf    # Pages 17-32 imposed
   ├── ...
   └── sig-013.pdf    # Pages 193-200 + blanks imposed
   ```

2. **Combined Mode** (`--output-type combined`):
   ```
   output/
   ├── complete-book.pdf     # All signatures in one file with breaks
   └── signatures/
       ├── sig-001.pdf
       ├── sig-002.pdf
       └── ...
   ```

3. **Single File Mode** (`--output-type single`):
   - All signatures in one PDF file
   - Clear page breaks between signatures for easy cutting

## Implementation Tasks

### Phase 1: Project Setup & Foundation ✅ COMPLETE
1. **Initialize Go Module** ✅
   - ✅ Create `go.mod` with appropriate module name
   - ✅ Set up basic project structure
   - ✅ Configure `.gitignore` for Go projects

2. **Setup CLI Framework** ✅
   - ✅ Initialize Cobra CLI framework
   - ✅ Create root command with global flags
   - ✅ Add version command
   - ✅ Configure Viper for configuration management

3. **Logging & Error Handling** ✅
   - ✅ Set up structured logging (logrus)
   - ✅ Create custom error types for different failure modes
   - ✅ Implement error wrapping and context preservation

### Phase 2: PDF Processing Foundation
4. **PDF Library Integration**
   - Integrate pdfcpu for PDF manipulation
   - Create PDF validator for input validation
   - Implement basic PDF reading and writing operations
   - Add support for PDF metadata extraction

5. **Basic PDF Operations**
   - Page extraction and manipulation
   - PDF merging and splitting capabilities
   - Page rotation and scaling
   - Coordinate system handling

### Phase 3: Imposition Logic
6. **Imposition Schemes & Signature Management**
   - Research and implement standard bookbinding imposition schemes:
     - **2-up**: Simple duplex printing (2 pages per sheet)
     - **4-up**: Booklet imposition (4 pages per sheet)
     - **8-up**: Signature imposition (8 pages per sheet)
     - **16-up**: Large signature (16 pages per sheet)
     - **32-up**: Extra large signature (for thin paper)
   - **Multi-signature handling for books**:
     - Automatic signature splitting for large documents
     - Configurable signature size (pages per signature)
     - Multiple output modes:
       - Single PDF with all signatures
       - Separate PDF files per signature
       - Combined: master PDF + individual signature files
   - **Signature calculation logic**:
     - Determine optimal signature size based on page count and binding method
     - Handle remainders (partial signatures with blank pages)
     - Support custom signature sizes for special requirements

7. **Page Calculator & Signature Planning**
   - **Signature-level calculations**:
     - Determine number of signatures needed for total page count
     - Calculate pages per signature (must be multiple of 4)
     - Handle partial signatures and blank page insertion
   - **Sheet calculations per signature**:
     - Calculate total sheets needed per signature based on imposition scheme
     - Handle odd page counts within signatures
     - Calculate page positioning and rotation for each scheme
   - **Multi-signature coordination**:
     - Ensure consistent page numbering across signatures
     - Handle section breaks and chapter boundaries
     - Support for different signature sizes within same book

8. **Core Imposition Engine**
   - **Single signature imposition**:
     - Implement page reordering logic for each scheme
     - Handle page scaling and positioning
     - Manage page margins and gutters
     - Support for different paper sizes
   - **Multi-signature imposition**:
     - Process each signature independently
     - Maintain consistent formatting across signatures
     - Generate signature identification (marks, numbering)
     - Handle cross-signature page references

### Phase 4: OpenTelemetry Integration
9. **Telemetry Infrastructure**
   - Set up OpenTelemetry SDK initialization
   - Configure OTLP exporters (HTTP/gRPC) for standard collector integration
   - Create telemetry configuration options with collector endpoint discovery
   - Support for both development (stdout) and production (OTLP) modes
   - Auto-detection of local collector availability

10. **Distributed Tracing**
    - Add tracing spans for major operations:
      - PDF loading and validation
      - Imposition calculation
      - Page processing
      - PDF generation and saving
    - Include relevant span attributes and events

11. **Metrics Collection**
    - **Counters**: 
      - Total PDF files processed
      - Success/failure rates
      - Pages processed
    - **Histograms**:
      - Processing time per operation
      - File size distributions
      - Memory usage patterns
    - **Gauges**:
      - Current memory usage
      - Active operations

### Phase 5: CLI Interface & Configuration
12. **Command Implementation**
    ```bash
    # Basic usage (auto-detects signature needs)
    imposition-cli impose input.pdf output.pdf
    
    # Single signature for small books
    imposition-cli impose input.pdf output.pdf \
      --scheme 8up \
      --signature-mode single
    
    # Multi-signature for larger books
    imposition-cli impose input.pdf output-dir/ \
      --scheme 16up \
      --signature-size 32 \
      --signature-mode multiple \
      --output-type separate
    
    # Combined output (master + individual signatures)
    imposition-cli impose input.pdf output.pdf \
      --scheme 8up \
      --signature-size 16 \
      --signature-mode auto \
      --output-type combined \
      --paper-size A4 \
      --margin 10mm \
      --binding-edge left
    ```

13. **Configuration Management**
    - Support configuration via:
      - Command line flags
      - Configuration file (YAML/JSON)
      - Environment variables
    - Configuration precedence and validation

14. **Advanced CLI Features**
    - Progress bars for long operations
    - Verbose/debug output modes
    - Dry-run mode for validation
    - Batch processing capabilities

### Phase 6: Testing & Quality
15. **Unit Testing**
    - Test all core imposition logic
    - Mock PDF operations for faster tests
    - Test error conditions and edge cases
    - Aim for >80% code coverage

16. **Integration Testing**
    - Test with real PDF files
    - Validate output PDF correctness
    - Test different imposition schemes
    - Performance benchmarks

17. **Test Fixtures**
    - Create sample PDF files for testing
    - Different page counts (odd/even)
    - Various page sizes and orientations
    - PDFs with different features (images, text, forms)

### Phase 7: Documentation & Distribution
18. **Documentation**
    - Comprehensive README with examples
    - Usage guide with imposition scheme explanations
    - API documentation for internal packages
    - Troubleshooting guide

19. **Build & Distribution**
    - Create Makefile for common operations
    - Set up cross-compilation for multiple platforms
    - Create release artifacts
    - Consider containerization (Docker)

## CLI Command Structure

### Root Command
```bash
imposition-cli [flags] [command]
```

**Global Flags:**
- `--config string`: Configuration file path
- `--verbose, -v`: Verbose output
- `--quiet, -q`: Suppress non-error output
- `--otel-endpoint string`: OTLP collector endpoint [default: "http://localhost:4318"]
- `--otel-protocol string`: OTLP protocol (http, grpc) [default: "http"]
- `--otel-disabled`: Disable telemetry export (stdout only)
- `--otel-insecure`: Use insecure connection to collector

### Main Command: `impose`
```bash
imposition-cli impose [flags] input.pdf output.pdf|output-dir/
```

**Core Imposition Flags:**
- `--scheme string`: Imposition scheme (2up, 4up, 8up, 16up, 32up) [default: auto]
- `--paper-size string`: Output paper size (A4, A3, Letter, Legal, Custom) [default: A4]
- `--margin string`: Page margins (e.g., "10mm", "0.5in") [default: "5mm"]
- `--binding-edge string`: Binding edge (left, right, top, bottom) [default: "left"]
- `--rotation int`: Page rotation in degrees [default: 0]
- `--scale-mode string`: Scaling mode (fit, fill, none) [default: "fit"]

**Signature Management Flags:**
- `--signature-mode string`: Signature handling (single, multiple, auto) [default: auto]
- `--signature-size int`: Pages per signature (must be multiple of 4) [default: auto]
- `--max-signature-size int`: Maximum pages per signature [default: 32]
- `--output-type string`: Output format (single, separate, combined) [default: single]
- `--signature-marks`: Add signature identification marks [default: false]
- `--signature-prefix string`: Prefix for individual signature files [default: "sig"]

**Processing Flags:**
- `--dry-run`: Validate input and show signature plan without processing
- `--parallel int`: Number of signatures to process in parallel [default: 4]

### Utility Commands
- `version`: Show version information
- `validate`: Validate PDF file without processing
- `info`: Show PDF information (pages, size, etc.)

## OpenTelemetry Implementation Details

### OTLP Collector Integration

The CLI tool uses standard OTLP exporters to send telemetry data to a local OpenTelemetry Collector, which can then forward data to various observability tools:

#### Local Development Setup
```yaml
# docker-compose.yml for local collector
version: '3.8'
services:
  otel-collector:
    image: otel/opentelemetry-collector-contrib:latest
    ports:
      - "4317:4317"   # OTLP gRPC
      - "4318:4318"   # OTLP HTTP
      - "8889:8889"   # Prometheus metrics
    volumes:
      - ./otel-collector-config.yaml:/etc/otelcol-contrib/otel-collector-config.yaml
    command: ["--config=/etc/otelcol-contrib/otel-collector-config.yaml"]

  # Example: otel-tui for local telemetry viewing
  otel-tui:
    image: ghcr.io/ymtdzzz/otel-tui:latest
    ports:
      - "8080:8080"
    environment:
      - OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318
```

#### Collector Configuration Example
```yaml
# otel-collector-config.yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:
  memory_limiter:
    limit_mib: 512

exporters:
  # Export to otel-tui or similar tools
  otlp/tui:
    endpoint: http://otel-tui:4318
    tls:
      insecure: true
  
  # Console output for debugging
  logging:
    loglevel: info

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [memory_limiter, batch]
      exporters: [otlp/tui, logging]
    
    metrics:
      receivers: [otlp]
      processors: [memory_limiter, batch]
      exporters: [otlp/tui, logging]
```

#### Exporter Selection Strategy
The CLI tool will:
1. **Auto-detect collector**: Check if OTLP endpoint is reachable
2. **Fallback gracefully**: Use stdout exporters if collector unavailable
3. **Configurable protocol**: Support both HTTP and gRPC OTLP protocols
4. **Environment-aware**: Read standard OTEL environment variables

#### Standard OTEL Environment Variables
- `OTEL_EXPORTER_OTLP_ENDPOINT`: Collector endpoint
- `OTEL_EXPORTER_OTLP_PROTOCOL`: Protocol (http/json, grpc)
- `OTEL_EXPORTER_OTLP_HEADERS`: Authentication headers if needed
- `OTEL_SERVICE_NAME`: Service identification
- `OTEL_RESOURCE_ATTRIBUTES`: Additional resource attributes

### Benefits of OTLP Collector Approach

1. **Vendor Neutrality**: No dependency on specific observability vendors (Jaeger, Prometheus)
2. **Flexibility**: Collector can route telemetry to any backend (Jaeger, Zipkin, Prometheus, etc.)
3. **Local Development**: Easy integration with tools like otel-tui, Jaeger UI, or custom dashboards
4. **Production Ready**: Same configuration works for cloud collectors (AWS X-Ray, GCP Cloud Trace)
5. **Standardized**: Uses OpenTelemetry standards throughout the pipeline
6. **Batching & Processing**: Collector handles efficient batching, sampling, and processing
7. **Resilience**: Collector provides buffering and retry logic for network issues

### Integration Examples

#### With otel-tui
```bash
# Start collector and otel-tui
docker-compose up -d

# Run CLI with telemetry
imposition-cli impose large-book.pdf output/ \
  --signature-mode multiple \
  --otel-endpoint http://localhost:4318

# View telemetry in otel-tui at http://localhost:8080
```

#### With Custom Tools
The collector can export to multiple destinations simultaneously:
- Local otel-tui for development
- File export for analysis
- Prometheus for metrics
- Jaeger for distributed tracing
- Custom HTTP endpoints

### Trace Hierarchy
```
impose_pdf (root span)
├── validate_input
├── plan_signatures
│   ├── analyze_document
│   ├── calculate_signature_split
│   └── determine_output_strategy
├── process_signatures (parallel spans)
│   ├── signature_N
│   │   ├── calculate_imposition
│   │   │   ├── determine_scheme
│   │   │   ├── calculate_sheets
│   │   │   └── generate_page_map
│   │   ├── process_pages
│   │   │   ├── extract_page_M
│   │   │   ├── transform_page_M
│   │   │   └── position_page_M
│   │   └── generate_signature_output
│   └── ... (additional signatures)
└── finalize_output
    ├── merge_signatures (if combined output)
    ├── create_master_pdf (if needed)
    └── save_final_output
```

### Key Metrics
- `imposition_pdfs_processed_total{scheme, signature_mode, success}`
- `imposition_signatures_created_total{scheme, size}`
- `imposition_processing_duration_seconds{operation, signature_count}`
- `imposition_pages_processed_total{scheme}`
- `imposition_signatures_processed_parallel{worker_count}`
- `imposition_file_size_bytes{type, signature_id}` (input/output per signature)
- `imposition_memory_usage_bytes{stage, signature_processing}`

### Span Attributes
- `pdf.input.path`
- `pdf.input.pages`
- `pdf.input.size_bytes`
- `imposition.scheme`
- `imposition.signature.mode` (single/multiple/auto)
- `imposition.signature.count`
- `imposition.signature.size`
- `imposition.signature.id` (for individual signature spans)
- `imposition.output.type` (single/separate/combined)
- `imposition.output.sheets_total`
- `imposition.paper_size`
- `imposition.parallel_workers`
- `error.type` (on failure)

## Error Handling Strategy

### Error Categories
1. **Input Validation Errors**
   - Invalid PDF file
   - Unsupported PDF features
   - Missing input file

2. **Processing Errors**
   - Memory exhaustion
   - PDF corruption during processing
   - Imposition calculation failures

3. **Output Errors**
   - Insufficient disk space
   - Write permission issues
   - Output path validation

### Error Response
- Structured error messages with actionable advice
- Error codes for programmatic handling
- Detailed logging with correlation IDs
- Graceful degradation where possible

## Performance Considerations

### Memory Management
- Stream processing for large PDFs when possible
- Configurable memory limits
- Progress reporting for long operations
- Garbage collection optimization

### Optimization Targets
- Process 100-page PDF in <10 seconds
- Memory usage <500MB for typical documents
- Support PDFs up to 1000 pages
- Concurrent page processing where safe

## Security Considerations
- Input validation and sanitization
- Safe temporary file handling
- Memory-safe PDF parsing
- No execution of embedded content

## Multi-Signature Workflow Considerations

### Print Shop Integration
- **Signature Identification**: Clear labeling for print shop workflow
- **Cutting Guides**: Visual guides for signature separation
- **Binding Instructions**: Metadata about signature order and binding
- **Quality Control**: Signature checksums and page count validation

### Advanced Signature Features
- **Mixed Signature Sizes**: Support different signature sizes within same book
- **Section Breaks**: Respect chapter/section boundaries when splitting
- **Color Signatures**: Handle color vs B&W signatures separately
- **Insert Pages**: Support for inserted plates or special pages
- **Grain Direction**: Consider paper grain in signature planning

### Performance with Large Books
- **Parallel Processing**: Process multiple signatures simultaneously
- **Memory Management**: Stream processing to handle very large documents
- **Progress Reporting**: Detailed progress for multi-signature jobs
- **Incremental Output**: Save signatures as they're completed

## Future Enhancements (Post-MVP)
- Web interface for the CLI tool
- Support for additional imposition schemes (perfect binding, case binding)
- Integration with print shop workflows and job tickets
- Batch processing with job queues for multiple books
- Plugin system for custom signature schemes
- GUI application wrapper with signature preview
- Support for bookbinding finishing marks and guides
- Integration with commercial binding equipment specifications

## Success Criteria
1. Successfully impose PDFs with all supported schemes
2. Generate bookbinding-ready output PDFs
3. Comprehensive telemetry and observability
4. Clean, maintainable, well-tested codebase
5. Excellent user experience with clear documentation
6. Performance meets target benchmarks