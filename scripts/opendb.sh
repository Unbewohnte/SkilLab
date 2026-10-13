#!/bin/bash

# Default values
DB_HOST="localhost"
DB_PORT="5432"
DB_USER=""
DB_PASSWORD=""
DB_NAME="postgres"

# Configuration file path (relative to script location)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/../configs/config.yaml"

# Function to parse YAML (simplified for this structure)
parse_yaml() {
    local yaml_file="$1"
    if [[ ! -f "$yaml_file" ]]; then
        echo "Config file not found: $yaml_file"
        echo "Create one first: cp configs/config.example.yaml configs/config.yaml"
        return 1
    fi
    
    # Extract database section using grep and sed
    DB_HOST=$(grep -A5 'database:' "$yaml_file" | grep 'host:' | cut -d'"' -f2)
    DB_PORT=$(grep -A5 'database:' "$yaml_file" | grep 'port:' | awk '{print $2}')
    DB_USER=$(grep -A5 'database:' "$yaml_file" | grep 'user:' | cut -d'"' -f2)
    DB_PASSWORD=$(grep -A5 'database:' "$yaml_file" | grep 'password:' | cut -d'"' -f2)
    DB_NAME=$(grep -A5 'database:' "$yaml_file" | grep 'name:' | cut -d'"' -f2)
}

# Function to get user input
get_user_input() {
    echo "Enter database connection details (press Enter to use defaults):"
    
    read -p "Host [$DB_HOST]: " user_host
    [[ -n "$user_host" ]] && DB_HOST="$user_host"
    
    read -p "Port [$DB_PORT]: " user_port
    [[ -n "$user_port" ]] && DB_PORT="$user_port"
    
    read -p "User [$DB_USER]: " user_user
    [[ -n "$user_user" ]] && DB_USER="$user_user"
    
    read -s -p "Password [hidden]: " user_password
    echo
    [[ -n "$user_password" ]] && DB_PASSWORD="$user_password"
    
    read -p "Database [$DB_NAME]: " user_name
    [[ -n "$user_name" ]] && DB_NAME="$user_name"
}

# Function to validate connection parameters
validate_params() {
    if [[ -z "$DB_USER" ]]; then
        echo "Error: Database user is required!"
        return 1
    fi
    
    if [[ -z "$DB_NAME" ]]; then
        echo "Error: Database name is required!"
        return 1
    fi
    
    return 0
}

# Function to connect to PostgreSQL
connect_to_postgres() {
    # Set password for psql (not recommended for production, but works for this use case)
    export PGPASSWORD="$DB_PASSWORD"
    
    # Build connection string
    if [[ -n "$DB_PASSWORD" ]]; then
        # Use connection string with password
        CONN_STRING="postgresql://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME"
    else
        # Use connection string without password (will prompt)
        CONN_STRING="postgresql://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME"
    fi
    
    echo "Connecting to PostgreSQL..."
    echo "Host: $DB_HOST, Port: $DB_PORT, User: $DB_USER, Database: $DB_NAME"
    echo "================================================================="
    
    # Connect to PostgreSQL using psql
    psql "$CONN_STRING"
    
    # Check connection result
    if [[ $? -ne 0 ]]; then
        echo "Failed to connect to PostgreSQL."
        echo "Please check your connection parameters and try again."
        return 1
    fi
    
    return 0
}

# Main script execution
main() {
    echo "PostgreSQL Connection Script"
    echo "============================"
    
    # Parse configuration file if it exists
    if [[ -f "$CONFIG_FILE" ]]; then
        echo "Loading configuration from: $CONFIG_FILE"
        parse_yaml "$CONFIG_FILE"
    else
        echo "Config file not found: $CONFIG_FILE"
        echo "Using default values or user input."
    fi
    
    # Get user input (will override config values)
    get_user_input
    
    # Validate parameters
    if ! validate_params; then
        exit 1
    fi
    
    # Connect to PostgreSQL
    connect_to_postgres
}

# Run main function
main