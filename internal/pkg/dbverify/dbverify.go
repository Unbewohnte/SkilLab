package dbverify

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// VerifyAllTables checks if all Go structs match the database schema
func VerifyAllTables(db *gorm.DB, models []interface{}) error {
	for _, model := range models {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(model); err != nil {
			return fmt.Errorf("failed to parse model %T: %v", model, err)
		}

		// Get database column info
		columns, err := db.Migrator().ColumnTypes(model)
		if err != nil {
			return fmt.Errorf("failed to get columns for table %s: %v", stmt.Schema.Table, err)
		}

		// Verify each field
		for _, field := range stmt.Schema.Fields {
			if err := verifyField(field, columns); err != nil {
				return fmt.Errorf("schema mismatch in table %s: %v", stmt.Schema.Table, err)
			}
		}
	}
	return nil
}

func verifyField(field *schema.Field, columns []gorm.ColumnType) error {
	// Find matching DB column
	var col gorm.ColumnType
	for _, c := range columns {
		if c.Name() == field.DBName {
			col = c
			break
		}
	}
	if col == nil {
		return fmt.Errorf("column %s not found in database", field.DBName)
	}

	// Check type compatibility
	gormType := strings.ToLower(field.FieldType.String())
	dbType := strings.ToLower(col.DatabaseTypeName())

	if !typesCompatible(gormType, dbType) {
		return fmt.Errorf("type mismatch for column %s: Go %s vs DB %s",
			field.DBName, field.FieldType, dbType)
	}

	// Check nullability
	if nullable, _ := col.Nullable(); nullable && !field.NotNull {
		return fmt.Errorf("nullability mismatch: column %s is NOT NULL in Go but nullable in DB",
			field.DBName)
	}

	return nil
}

func typesCompatible(goType, dbType string) bool {
	typeMapping := map[string]map[string]bool{
		"bool": {
			"boolean": true,
			"bool":    true,
			"tinyint": true,
		},
		"int": {
			"integer": true,
			"int":     true,
			"int4":    true,
		},
		"int64": {
			"bigint": true,
			"int8":   true,
		},
		"float64": {
			"double precision": true,
			"float8":           true,
		},
		"string": {
			"text":      true,
			"varchar":   true,
			"character": true,
			"char":      true,
		},
		"time.time": {
			"timestamp":   true,
			"timestamptz": true,
			"datetime":    true,
		},
		"uuid": {
			"uuid": true,
		},
	}

	goType = strings.ToLower(goType)
	dbType = strings.ToLower(dbType)

	for goKind, dbTypes := range typeMapping {
		if strings.Contains(goType, goKind) {
			return dbTypes[dbType]
		}
	}
	return false
}
