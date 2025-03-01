package utils

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
	"marauders_map/db"
	"net/http"
)

var marauders_db *sql.DB
var q *db.Queries

func InitDB() error {
	fmt.Println("Beginning Database Initialization")

	_db, err := sql.Open("sqlite3", "db.db")
	if err != nil {
		return err
	}

	marauders_db = _db
	q = db.New(_db)

	fmt.Println("Finished Database Initialization")
	return nil
}

func CreateSubmitAttempt(c *gin.Context, lab int64, step int64, srn string, is_correct bool, message string, mac_address string) bool {
	var is_correct_int int64 = 0
	if is_correct {
		is_correct_int = 1
	}

	message_sql_nullstr := sql.NullString{String: "", Valid: false}
	if message != "" {
		message_sql_nullstr.String = message
		message_sql_nullstr.Valid = true
	}

	mac_address_sql_nullstr := sql.NullString{String: "", Valid: false}
	if mac_address != "" {
		mac_address_sql_nullstr.String = mac_address
		mac_address_sql_nullstr.Valid = true
	}

	args := db.AddSubmitAttemptParams{
		Lab:        lab,
		Step:       step,
		Srn:        srn,
		IsCorrect:  is_correct_int,
		Message:    message_sql_nullstr,
		Macaddress: mac_address_sql_nullstr,
	}

	err := q.AddSubmitAttempt(c, args)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"message": "Something went wrong while creating submission attempt. Please alert your nearest TA!",
		})
		return false
	}
	return true
}

func GetUserProgressForLab(c *gin.Context, lab int64, srn string) (int64, bool) {
	args := db.GetUserProgressForLabParams{
		Lab: lab,
		Srn: srn,
	}

	progress, err := q.GetUserProgressForLab(c, args)
	if err != nil {
		if err == sql.ErrNoRows {
			return -1, true
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"message": "Something went wrong while getting progress. Please alert your nearest TA!",
		})
		return 0, false
	}

	return progress, true
}

func GetSubmissionsForLab(c *gin.Context, lab int64, id int64) ([]db.Submit, error) {
	return q.GetSubmissionsForLab(c, db.GetSubmissionsForLabParams{Lab: lab, ID: id})
}
