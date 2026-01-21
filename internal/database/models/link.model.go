package models

import "gorm.io/gorm"

type LinkRequestItem struct {
	CustomCode string `json:"code,omitempty" validate:"omitempty,alphanum,max=36"`
	Redirect   string `json:"url"`
}

type LinkRequest struct {
	Links []LinkRequestItem `json:"links"`
}

type LinkResponse struct {
	Links []LinkResponseItem `json:"data"`
}

type LinkResponseItem struct {
	Uuid     string `gorm:"primaryKey;type:uuid;not null;column:uuid" json:"uuid"`
	Code     string `gorm:"uniqueIndex;type:varchar(36);not null;column:code" json:"code"`
	Redirect string `gorm:"type:text;not null;column:redirect" json:"redirect"`
	Visits   int    `gorm:"default:0;not null;column:visits" json:"visits"`
}

type Link struct {
	gorm.Model
	LinkResponseItem
}
