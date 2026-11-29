package keeper

import "strconv"

func strconvFormatInt64(v int64) string   { return strconv.FormatInt(v, 10) }
func strconvFormatUint64(v uint64) string { return strconv.FormatUint(v, 10) }
