package setting

import (
	"github.com/gin-gonic/gin"
)

type Database struct {
	User     string
	Password string
	Host     string
	Name     string
}

var MySQLSetting = &Database{
	User:     "root",
	Password: "lwnznxf5555",
	Host:     "127.0.0.1:3306",
	Name:     "db05",
}

const (
	OSSAccessKeyID     = ""
	OSSAccessKeySecret = ""
	OSSEndpoint        = ""
	OSSBucketName      = ""
	OSSBaseURL         = ""
)

var Mode = gin.ReleaseMode
