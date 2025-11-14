package model

// --- Structs Pagination (Sudah Ada) ---

type MetaInfo struct {
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
	Total  int    `json:"total"`
	Pages  int    `json:"pages"`
	SortBy string `json:"sortBy"`
	Order  string `json:"order"`
	Search string `json:"search"`
}

type UserResponse struct {
	Data []User   `json:"data"`
	Meta MetaInfo `json:"meta"`
}

type AlumniResponse struct {
	Data []Alumni `json:"data"`
	Meta MetaInfo `json:"meta"`
}

// --- Structs Generik ---

// ErrorResponse adalah struct standar untuk semua balasan error
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse untuk pesan sukses (biasanya untuk PUT/DELETE)
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// --- Structs Wrapper Auth (Sudah Ada) ---

type APILoginResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Data    LoginResponse `json:"data"`
}

type APIRegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    User   `json:"data"`
}

// --- Structs Wrapper Alumni ---

// APICreateAlumniResponse untuk balasan /alumni [post]
type APICreateAlumniResponse struct {
	Message string `json:"message"`
	Alumni  Alumni `json:"alumni"`
}

// APIAlumniResponse untuk balasan satu alumni (get by id, get by user id)
type APIAlumniResponse struct {
	Success bool   `json:"success"`
	Data    Alumni `json:"data"`
}

// APIAlumniListResponse untuk balasan daftar alumni (GetAllAlumni)
type APIAlumniListResponse struct {
	Success bool     `json:"success"`
	Data    []Alumni `json:"data"`
}

// --- Structs Wrapper Pekerjaan ---

// APIPekerjaanResponse untuk balasan satu pekerjaan
type APIPekerjaanResponse struct {
	Success bool      `json:"success"`
	Data    Pekerjaan `json:"data"`
}

// APIPekerjaanListResponse untuk balasan daftar pekerjaan
type APIPekerjaanListResponse struct {
	Success bool        `json:"success"`
	Data    []Pekerjaan `json:"data"`
}

// --- Structs Wrapper File ---

// APIFileUploadResponse untuk balasan upload file
type APIFileUploadResponse struct {
	Message string             `json:"message"`
	Data    FileUploadResponse `json:"data"`
}

// APIFileResponse untuk balasan satu file metadata
type APIFileResponse struct {
	Success bool               `json:"success"`
	Data    FileUploadResponse `json:"data"`
}

// APIFileListResponse untuk balasan daftar file metadata
type APIFileListResponse struct {
	Success bool                 `json:"success"`
	Data    []FileUploadResponse `json:"data"`
}