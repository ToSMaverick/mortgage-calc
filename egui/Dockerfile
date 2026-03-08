FROM rust:1.86-slim AS builder

# Install dependencies
RUN apt-get update && \
    apt-get install -y pkg-config libssl-dev libgtk-3-dev \
    libxcb-shape0-dev libxcb-xfixes0-dev libxkbcommon-dev \
    && rm -rf /var/lib/apt/lists/*

# Create a new empty project
WORKDIR /app
RUN mkdir -p src && echo 'fn main() { println!("Hello, world!"); }' > src/main.rs
COPY Cargo.toml .
COPY Cargo.lock* .

# Build dependencies - this step is cached unless Cargo.toml changes
RUN cargo build --release
RUN rm -rf src

# Copy application code
COPY . .

# Build the application
RUN cargo build --release

# Runtime stage
FROM debian:bookworm-slim

# Install runtime dependencies
RUN apt-get update && \
    apt-get install -y libgtk-3-0 libxcb-shape0 libxcb-xfixes0 \
    && rm -rf /var/lib/apt/lists/*

# Copy the binary from the builder stage
COPY --from=builder /app/target/release/mortgage-calculator /usr/local/bin/

# Create a non-root user to run the application
RUN useradd -ms /bin/bash appuser
USER appuser
WORKDIR /home/appuser

# Command to run
ENTRYPOINT ["mortgage-calculator"]
CMD ["--help"]
