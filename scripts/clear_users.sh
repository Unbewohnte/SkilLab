#!/bin/bash

# PostgreSQL Cascade Deletion Script
# Deletes all rows from table with CASCADE option to handle foreign keys

# Default values
DB_HOST="localhost"
DB_PORT="5432"
DB_USER=""
DB_PASSWORD=""
DB_NAME=""
TABLE_NAME="users"

# Configuration file path
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/../configs/config.yaml"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Function to print colored messages
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_debug() {
    echo -e "${PURPLE}[DEBUG]${NC} $1"
}

# Function to parse YAML config file
parse_config() {
    local config_file="$1"
    
    if [[ ! -f "$config_file" ]]; then
        print_warning "Config file not found: $config_file"
        print_warning "Create one first: cp configs/config.example.yaml configs/config.yaml"
        return 1
    fi
    
    print_info "Loading configuration from: $config_file"
    
    # Parse YAML values
    DB_HOST=$(grep -A5 'database:' "$config_file" | grep 'host:' | sed -e 's/.*host: *//' -e 's/[ \t]*$//' -e 's/^"//' -e 's/"$//' -e "s/^'//" -e "s/'$//")
    DB_PORT=$(grep -A5 'database:' "$config_file" | grep 'port:' | sed -e 's/.*port: *//' -e 's/[ \t]*$//')
    DB_USER=$(grep -A5 'database:' "$config_file" | grep 'user:' | sed -e 's/.*user: *//' -e 's/[ \t]*$//' -e 's/^"//' -e 's/"$//' -e "s/^'//" -e "s/'$//")
    DB_PASSWORD=$(grep -A5 'database:' "$config_file" | grep 'password:' | sed -e 's/.*password: *//' -e 's/[ \t]*$//' -e 's/^"//' -e 's/"$//' -e "s/^'//" -e "s/'$//")
    DB_NAME=$(grep -A5 'database:' "$config_file" | grep 'name:' | sed -e 's/.*name: *//' -e 's/[ \t]*$//' -e 's/^"//' -e 's/"$//' -e "s/^'//" -e "s/'$//")
    
    # Set defaults if not found
    [[ -z "$DB_HOST" ]] && DB_HOST="localhost"
    [[ -z "$DB_PORT" ]] && DB_PORT="5432"
    
    return 0
}

# Function to get user input
get_user_input() {
    echo ""
    print_info "Enter database connection details (press Enter to use defaults):"
    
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
    
    read -p "Table name [$TABLE_NAME]: " user_table
    [[ -n "$user_table" ]] && TABLE_NAME="$user_table"
}

# Function to validate parameters
validate_params() {
    local errors=0
    
    if [[ -z "$DB_USER" ]]; then
        print_error "Database user is required!"
        errors=$((errors + 1))
    fi
    
    if [[ -z "$DB_NAME" ]]; then
        print_error "Database name is required!"
        errors=$((errors + 1))
    fi
    
    if [[ -z "$TABLE_NAME" ]]; then
        print_error "Table name is required!"
        errors=$((errors + 1))
    fi
    
    return $errors
}

# Function to check if table exists
check_table_exists() {
    export PGPASSWORD="$DB_PASSWORD"
    
    local exists=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "
        SELECT EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_schema = 'public' 
            AND table_name = '$TABLE_NAME'
        );
    " 2>/dev/null | tr -d ' \t\n\r')
    
    unset PGPASSWORD
    
    if [[ "$exists" == "t" ]]; then
        return 0
    else
        return 1
    fi
}

# Function to get foreign key dependencies
get_foreign_key_dependencies() {
    export PGPASSWORD="$DB_PASSWORD"
    
    local dependencies
    dependencies=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "
        SELECT 
            tc.table_name || ' (ON DELETE: ' || rc.delete_rule || ')'
        FROM 
            information_schema.table_constraints AS tc 
            JOIN information_schema.key_column_usage AS kcu
              ON tc.constraint_name = kcu.constraint_name
            JOIN information_schema.constraint_column_usage AS ccu
              ON ccu.constraint_name = tc.constraint_name
            JOIN information_schema.referential_constraints AS rc
              ON rc.constraint_name = tc.constraint_name
        WHERE 
            tc.constraint_type = 'FOREIGN KEY' 
            AND ccu.table_name = '$TABLE_NAME'
        ORDER BY tc.table_name;
    " 2>/dev/null)
    
    unset PGPASSWORD
    
    echo "$dependencies"
}

# Function to count rows in table
count_table_rows() {
    local table_name="$1"
    
    export PGPASSWORD="$DB_PASSWORD"
    
    local count=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "
        SELECT COUNT(*) FROM $table_name;
    " 2>/dev/null | tr -d ' \t\n\r')
    
    unset PGPASSWORD
    
    if [[ "$count" =~ ^[0-9]+$ ]]; then
        echo "$count"
    else
        echo "0"
    fi
}

# Function to list all tables
list_all_tables() {
    export PGPASSWORD="$DB_PASSWORD"
    
    print_info "Available tables in database '$DB_NAME':"
    
    psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "
        SELECT table_name 
        FROM information_schema.tables 
        WHERE table_schema = 'public'
        ORDER BY table_name;
    " 2>/dev/null | while read -r table; do
        if [[ -n "$table" ]]; then
            echo "  - $table"
        fi
    done
    
    unset PGPASSWORD
}

# Function to confirm cascade deletion
confirm_cascade_deletion() {
    local dependencies="$1"
    
    echo ""
    print_warning "=================================================================="
    print_warning "WARNING: This will delete ALL rows from '$TABLE_NAME' table"
    print_warning "using CASCADE, which will also delete rows from related tables!"
    print_warning "=================================================================="
    echo ""
    
    local row_count
    row_count=$(count_table_rows "$TABLE_NAME")
    
    if [[ "$row_count" -eq 0 ]]; then
        print_info "The '$TABLE_NAME' table is already empty."
        return 2
    fi
    
    print_info "Found $row_count rows in '$TABLE_NAME' table."
    
    if [[ -n "$dependencies" ]]; then
        echo ""
        print_warning "The following tables have foreign key constraints to '$TABLE_NAME':"
        echo "$dependencies" | while read -r dep; do
            if [[ -n "$dep" ]]; then
                echo "  - $dep"
            fi
        done
        echo ""
        print_warning "Rows from these tables will also be deleted!"
    fi
    
    echo ""
    read -p "Are you sure you want to continue? (yes/NO): " confirmation
    
    if [[ "${confirmation,,}" == "yes" ]]; then
        return 0
    else
        print_info "Operation cancelled."
        return 1
    fi
}

# Function to delete with cascade
delete_with_cascade() {
    local dependencies="$1"
    
    # Get counts before deletion
    print_info "Counting rows before deletion..."
    local main_count_before
    main_count_before=$(count_table_rows "$TABLE_NAME")
    
    # Get dependent table counts
    declare -A dep_counts_before
    if [[ -n "$dependencies" ]]; then
        echo "$dependencies" | while read -r dep; do
            if [[ -n "$dep" ]]; then
                local dep_table
                dep_table=$(echo "$dep" | cut -d' ' -f1)
                local count
                count=$(count_table_rows "$dep_table")
                if [[ "$count" -gt 0 ]]; then
                    dep_counts_before["$dep_table"]=$count
                    print_info "  - $dep_table: $count rows"
                fi
            fi
        done
    fi
    
    # Confirm deletion
    confirm_cascade_deletion "$dependencies"
    local confirm_result=$?
    
    case $confirm_result in
        0)  # User confirmed
            export PGPASSWORD="$DB_PASSWORD"
            
            print_info "Executing DELETE FROM $TABLE_NAME CASCADE..."
            
            # First check for non-cascade foreign keys
            print_debug "Checking foreign key constraints..."
            local non_cascade_fks
            non_cascade_fks=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "
                SELECT 
                    tc.table_name as child_table,
                    rc.delete_rule
                FROM 
                    information_schema.table_constraints AS tc 
                    JOIN information_schema.referential_constraints AS rc
                      ON rc.constraint_name = tc.constraint_name
                    JOIN information_schema.constraint_column_usage AS ccu
                      ON ccu.constraint_name = tc.constraint_name
                WHERE 
                    tc.constraint_type = 'FOREIGN KEY' 
                    AND ccu.table_name = '$TABLE_NAME'
                    AND rc.delete_rule != 'CASCADE';
            " 2>/dev/null)
            
            # Build SQL commands
            local sql_commands="BEGIN;"
            
            # If there are non-cascade FKs, we need to handle them
            if [[ -n "$non_cascade_fks" ]] && [[ ! "$non_cascade_fks" =~ "0 rows" ]]; then
                print_warning "Some foreign keys are not CASCADE. Attempting to disable constraints..."
                sql_commands+="SET session_replication_role = 'replica';"
            fi
            
            # Add the cascade delete
            sql_commands+="DELETE FROM $TABLE_NAME CASCADE;"
            
            # Re-enable constraints if they were disabled
            if [[ -n "$non_cascade_fks" ]] && [[ ! "$non_cascade_fks" =~ "0 rows" ]]; then
                sql_commands+="SET session_replication_role = 'origin';"
            fi
            
            sql_commands+="COMMIT;"
            
            # Execute the SQL
            local delete_result
            delete_result=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "$sql_commands" 2>&1)
            
            unset PGPASSWORD
            
            # Check result
            if echo "$delete_result" | grep -q "ERROR"; then
                print_error "CASCADE deletion failed:"
                echo "$delete_result"
                
                # Offer alternative solutions
                echo ""
                print_info "Alternative solutions:"
                print_info "1. Delete from child tables first:"
                echo "   DELETE FROM child_table WHERE user_id IN (SELECT id FROM users);"
                echo "   DELETE FROM users;"
                print_info "2. Use TRUNCATE (faster, cannot rollback):"
                echo "   TRUNCATE TABLE $TABLE_NAME CASCADE;"
                print_info "3. Temporarily disable all triggers:"
                echo "   ALTER TABLE child_table DISABLE TRIGGER ALL;"
                echo "   -- Perform deletions"
                echo "   ALTER TABLE child_table ENABLE TRIGGER ALL;"
                
                return 1
            else
                # Get counts after deletion
                local main_count_after
                main_count_after=$(count_table_rows "$TABLE_NAME")
                
                if [[ "$main_count_after" -eq 0 ]]; then
                    local total_deleted=$main_count_before
                    
                    # Calculate dependent table deletions
                    if [[ ${#dep_counts_before[@]} -gt 0 ]]; then
                        echo ""
                        print_info "Dependent tables affected:"
                        for dep_table in "${!dep_counts_before[@]}"; do
                            local count_before=${dep_counts_before[$dep_table]}
                            local count_after
                            count_after=$(count_table_rows "$dep_table")
                            local rows_deleted=$((count_before - count_after))
                            total_deleted=$((total_deleted + rows_deleted))
                            echo "  - $dep_table: $rows_deleted rows deleted"
                        done
                    fi
                    
                    print_success "Successfully deleted $main_count_before rows from '$TABLE_NAME' table."
                    print_success "Total rows deleted (including dependent tables): $total_deleted"
                    return 0
                else
                    print_error "Failed to delete all rows. $main_count_after rows still exist."
                    return 1
                fi
            fi
            ;;
        1)  # User cancelled
            return 1
            ;;
        2)  # Table already empty
            return 0
            ;;
    esac
}

# Main function
main() {
    echo ""
    print_info "===================================================="
    print_info "PostgreSQL Cascade Deletion Script"
    print_info "===================================================="
    
    # Parse configuration file
    parse_config "$CONFIG_FILE"
    
    # Get user input (overrides config values)
    get_user_input
    
    # Validate parameters
    if ! validate_params; then
        print_error "Invalid configuration. Exiting."
        exit 1
    fi
    
    # Check if psql is available
    if ! command -v psql &> /dev/null; then
        print_error "psql command not found. Please install PostgreSQL client."
        exit 1
    fi
    
    # Check connection
    print_info "Testing database connection..."
    export PGPASSWORD="$DB_PASSWORD"
    if ! psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "\q" &> /dev/null; then
        unset PGPASSWORD
        print_error "Cannot connect to database. Please check your credentials."
        exit 1
    fi
    unset PGPASSWORD
    
    # Check if table exists
    if ! check_table_exists; then
        print_error "Table '$TABLE_NAME' does not exist in database '$DB_NAME'."
        list_all_tables
        exit 1
    fi
    
    # Get foreign key dependencies
    print_info "Checking foreign key constraints for '$TABLE_NAME'..."
    local dependencies
    dependencies=$(get_foreign_key_dependencies)
    
    if [[ -n "$dependencies" ]]; then
        echo ""
        print_warning "Foreign key dependencies found:"
        echo "$dependencies" | while read -r dep; do
            if [[ -n "$dep" ]]; then
                echo "  - $dep"
            fi
        done
    else
        print_info "No foreign key dependencies found."
    fi
    
    # Delete with cascade
    if delete_with_cascade "$dependencies"; then
        print_info "Operation completed successfully."
        exit 0
    else
        print_error "Operation failed."
        exit 1
    fi
}

# Run the script
main