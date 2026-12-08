package filex

import "os"

// IsExecOwner returns true if the file mode indicates the owner has execute permission.
func IsExecOwner(mode os.FileMode) bool {
	return mode&0o100 != 0
}

// IsExecGroup returns true if the file mode indicates the group has execute permission.
func IsExecGroup(mode os.FileMode) bool {
	return mode&0o010 != 0
}

// IsExecOther returns true if the file mode indicates others have execute permission.
func IsExecOther(mode os.FileMode) bool {
	return mode&0o001 != 0
}

// IsExecAny returns true if the file mode indicates any of the owner, group, or others have execute permission.
func IsExecAny(mode os.FileMode) bool {
	return mode&0o111 != 0
}

// IsExecNone returns true if the file mode indicates no one has execute permission.
func IsExecNone(mode os.FileMode) bool {
	return mode&0o111 == 0
}

// IsExecAll returns true if the file mode indicates all of the owner, group, and others have execute permission.
func IsExecAll(mode os.FileMode) bool {
	return mode&0o111 == 0o111
}
