package app

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

func WriteReport(w io.Writer, result DecryptResult) error {
