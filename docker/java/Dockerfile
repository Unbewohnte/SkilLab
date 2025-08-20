FROM openjdk:17-jdk-slim

# Install dependencies
RUN apt-get update && apt-get install -y \
    jq \
    time

# Create runner directory
RUN mkdir -p /runner
COPY run.sh /runner/run.sh
RUN chmod +x /runner/run.sh

WORKDIR /workspace

ENTRYPOINT ["/runner/run.sh"]