package pgpipe

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type MockTable struct {
	FID  uint   `gorm:"column:fid"`
	Name string `gorm:"column:name"`
	Tags string `gorm:"column:tags"`
}

var mockData = []MockTable{
	{FID: 12, Name: "blah blah", Tags: "test,testing"},
	{FID: 32, Name: "foobar", Tags: "test,tesing"},
}

var mockSchema = Schema{
	Table:            "pgpipe_mock_table",
	Column:           "name",
	ForeignKeyColumn: "fid",
}

func (m MockTable) TableName() string {
	return "pgpipe_mock_table"
}

var testDBConn *gorm.DB

func TestMain(m *testing.M) {
	var err error
	testDBConn, err = gorm.Open(postgres.Open("postgresql://username:password@127.0.0.1:5432/test"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// create mock table
	if err := testDBConn.AutoMigrate(&MockTable{}); err != nil {
		panic(err)
	}

	// create mock data
	if err := testDBConn.Create(mockData).Error; err != nil {
		panic(err)
	}

	// run tests
	code := m.Run()

	// drop mock table
	if err := testDBConn.Migrator().DropTable(&MockTable{}); err != nil {
		panic(err)
	}

	// exit
	os.Exit(code)
}
