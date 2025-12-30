package requests

type ReregisterRequest struct {
	StudentID                            uint   `json:"student_id" binding:"required"`
	BirthCertificate                     string `json:"akta_kelahiran"`
	BirthCertificateVerification         bool   `json:"verifikasi_akta_kelahiran"`
	FamilyCard                           string `json:"kartu_keluarga"`
	FamilyCardVerification               bool   `json:"verifikasi_kk"`
	SchoolLeavingCertificate             string `json:"skl"`
	SchoolLeavingCertificateVerification bool   `json:"verifikasi_skl"`
	TransferProof                        string `json:"bukti_transfer"`
	TransferProofVerification            bool   `json:"verifikasi_bukti_transfer"`
	Photo                                string `json:"foto"`
	PhotoVerification                    bool   `json:"verifikasi_foto"`
}
