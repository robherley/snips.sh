set shell := ["bash", "-euo", "pipefail", "-c"]
set positional-arguments

root := justfile_directory()
onnx_dir := env("ONNX_DIR", root / "third_party/onnxruntime")
onnx_lib := onnx_dir / "lib"
output := env("OUTPUT", root / "bin/snips.sh")
extldflags := if os() == "macos" { "-Wl,-rpath," + onnx_lib + " -Wl,-no_warn_duplicate_libraries" } else { "-Wl,-rpath," + onnx_lib }

onnx_version := "1.23.2"
onnx_sha256 := "25fe172f7fcdf34f2b5b02c8b997f6b88abc282956849d4af4335af23d0c4e4a"

export CGO_ENABLED := "1"
export CGO_CFLAGS := "-I" + onnx_dir / "include"
export CGO_LDFLAGS := "-L" + onnx_lib + " -lonnxruntime"
export DYLD_LIBRARY_PATH := onnx_lib + replace_regex(env("DYLD_LIBRARY_PATH", ""), "^(.+)$", ":$1")
export LD_LIBRARY_PATH := onnx_lib + replace_regex(env("LD_LIBRARY_PATH", ""), "^(.+)$", ":$1")

default:
    @just --list

_check-onnx:
    @test -d "{{ onnx_dir }}" || { echo "ONNX runtime not found at {{ onnx_dir }}" >&2; echo "Run: just vendor-onnxruntime" >&2; exit 1; }

# Run the application locally
run *args: _check-onnx
    go run -ldflags '-extldflags "{{ extldflags }}"' . "$@"

# Build bin/snips.sh (override with OUTPUT=/path)
build *args: _check-onnx
    mkdir -p "$(dirname "{{ output }}")"
    go build -ldflags '-extldflags "{{ extldflags }}"' -o "{{ output }}" . "$@"

# Run the application in development mode (with live reload)
dev: _check-onnx
    air

# Run Docker Compose for test services
test-compose *args:
    @docker compose --file "{{ root }}/docker-compose.test.yml" --project-name snips-tests "$@"

# Run all tests (optionally write Go test JSON: just test path/to/results.json)
test jsonfile="": _check-onnx (test-compose "up" "--detach" "--wait")
    @gotestsum {{ if jsonfile == "" { "" } else { "--jsonfile " + quote(jsonfile) } }} --raw-command -- go test -json -ldflags '-linkmode external -extldflags "{{ extldflags }}"' ./...

# Run all linters
lint: lint-go lint-web

# Lint Go code
lint-go *args: _check-onnx
    golangci-lint run "$@"

# Lint web code
lint-web:
    biome check

# Run goose with the supplied arguments
migrate *args:
    goose "$@"

# Generate mocks with mockery
mocks *args:
    mockery "$@"

# Record one or more tapes from docs/tapes
record-tape tape *tapes:
    #!/usr/bin/env bash
    for tape in "$@"; do
      vhs "{{ root }}/docs/tapes/$tape.tape" -o "{{ root }}/docs/tapes/$tape.gif"
    done

# Connect with a fresh temporary SSH key
ssh-tmp *args:
    #!/usr/bin/env bash
    tmpdir="$(mktemp -d)"; trap 'rm -rf "$tmpdir"' EXIT
    ssh-keygen -t ecdsa -f "$tmpdir/id_ecdsa" -q -N ""
    ssh -F /dev/null -i "$tmpdir/id_ecdsa" -o IdentitiesOnly=yes "$@"

# Download ONNX Runtime for the current or TARGETOS/TARGETARCH platform
vendor-onnxruntime:
    #!/usr/bin/env bash
    os_name="${TARGETOS:-$(uname -s)}"
    arch_name="${TARGETARCH:-$(uname -m)}"

    case "$os_name" in
      darwin|Darwin) os=osx; extension=dylib ;;
      linux|Linux) os=linux; extension=so ;;
      *) echo "Unsupported OS: $os_name" >&2; exit 1 ;;
    esac

    case "$arch_name" in
      amd64|x86_64) arch=x64 ;;
      arm64|aarch64) arch=arm64 ;;
      *) echo "Unsupported architecture: $arch_name" >&2; exit 1 ;;
    esac

    # The official Microsoft NuGet package includes headers and native libraries
    # for every supported platform. Verify the pinned package before extracting.
    vendor_dir="${VENDOR_DIR:-{{ root }}/third_party}"
    mkdir -p "$vendor_dir"
    temp_dir="$(mktemp -d "$vendor_dir/.onnxruntime.XXXXXX")"
    trap 'rm -rf "$temp_dir"' EXIT
    archive="$temp_dir/onnxruntime.nupkg"
    platform="$os-$arch"
    package_url="https://api.nuget.org/v3-flatcontainer/microsoft.ml.onnxruntime/{{ onnx_version }}/microsoft.ml.onnxruntime.{{ onnx_version }}.nupkg"

    echo "Downloading ONNX Runtime {{ onnx_version }} for $platform..."
    curl -fSL --retry 3 "$package_url" -o "$archive"

    if command -v sha256sum >/dev/null; then
      actual_checksum="$(sha256sum "$archive" | awk '{print $1}')"
    else
      actual_checksum="$(shasum -a 256 "$archive" | awk '{print $1}')"
    fi

    if [[ "$actual_checksum" != "{{ onnx_sha256 }}" ]]; then
      echo "Checksum verification failed" >&2
      echo "Expected: {{ onnx_sha256 }}" >&2
      echo "Actual:   $actual_checksum" >&2
      exit 1
    fi

    extracted_dir="$temp_dir/onnxruntime"
    mkdir -p "$extracted_dir/include" "$extracted_dir/lib"
    unzip -qj "$archive" 'build/native/include/*.h' -d "$extracted_dir/include"
    unzip -qj "$archive" "runtimes/$platform/native/*.$extension" -d "$extracted_dir/lib"
    unzip -qj "$archive" LICENSE ThirdPartyNotices.txt -d "$extracted_dir"

    # The package contains unversioned filenames but the linker records a
    # versioned SONAME (Linux) or install name (macOS).
    if [[ "$os" == linux ]]; then
      ln -s libonnxruntime.so "$extracted_dir/lib/libonnxruntime.so.1"
    else
      ln -s libonnxruntime.dylib "$extracted_dir/lib/libonnxruntime.{{ onnx_version }}.dylib"
    fi

    install_dir="$vendor_dir/onnxruntime"
    rm -rf "$install_dir"
    mv "$extracted_dir" "$install_dir"

    echo "ONNX Runtime installed to $install_dir"
