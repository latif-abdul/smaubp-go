package models

import "time"

type Student struct {
	ID                  uint       `gorm:"primaryKey;column:id" json:"id"`
	Email               string     `gorm:"type:varchar(255);unique;column:email" json:"email"`
	FullName            string     `gorm:"type:varchar(255);column:nama_lengkap" json:"full_name"`
	Gender              string     `gorm:"type:varchar(50);column:jenis_kelamin" json:"gender"`
	PlaceOfBirth        string     `gorm:"type:varchar(255);column:tempat_lahir" json:"place_of_birth"`
	DateOfBirth         string     `gorm:"type:date;column:tanggal_lahir" json:"date_of_birth"`
	SourceSchool        string     `gorm:"type:varchar(255);column:asal_sekolah" json:"source_school"`
	SourceSchoolAddress string     `gorm:"type:text;column:alamat_sekolah" json:"source_school_address"`
	FatherName          string     `gorm:"type:varchar(255);column:nama_ayah" json:"father_name"`
	MotherName          string     `gorm:"type:varchar(255);column:nama_ibu" json:"mother_name"`
	FatherPhoneNumber   string     `gorm:"type:varchar(20);column:nomor_hp_ayah" json:"father_phone_number"`
	MotherPhoneNumber   string     `gorm:"type:varchar(20);column:nomor_hp_ibu" json:"mother_phone_number"`
	FatherOccupation    string     `gorm:"type:varchar(255);column:pekerjaan_ayah" json:"father_occupation"`
	MotherOccupation    string     `gorm:"type:varchar(255);column:pekerjaan_ibu" json:"mother_occupation"`
	FatherIncome        string     `gorm:"type:varchar(255);column:penghasilan_ayah" json:"father_income"`
	MotherIncome        string     `gorm:"type:varchar(255);column:penghasilan_ibu" json:"mother_income"`
	AdmissionRoute      string     `gorm:"type:varchar(100);column:jalur_masuk" json:"admission_route"`
	Photo               string     `gorm:"type:varchar(255);column:foto" json:"photo"`
	ProofOfPayment      string     `gorm:"type:varchar(255);column:bukti_pembayaran" json:"proof_of_payment"`
	RegistrationNumber  string     `gorm:"type:varchar(100);unique;column:no_pendaftaran" json:"registration_number"`
	Status              string     `gorm:"type:varchar(50);column:status" json:"status"`
	WhatsAppNumber      string     `gorm:"type:varchar(20);column:no_wa" json:"whatsapp_number"`
	BatchID             uint       `gorm:"index;column:batch_id" json:"batch_id"`
	Certificate         string     `gorm:"type:varchar(255);column:sertifikat" json:"certificate"`
	GraduationStatus    string     `gorm:"type:varchar(50);column:status_lulus" json:"graduation_status"`
	NIK                 string     `gorm:"type:varchar(20);unique;column:nik" json:"nik"`
	NISN                string     `gorm:"type:varchar(20);unique;column:nisn" json:"nisn"`
	ChildNumber         string     `gorm:"type:varchar(10);column:anak_ke" json:"child_number"`
	NumberOfSiblings    string     `gorm:"type:varchar(10);column:jumlah_saudara" json:"number_of_siblings"`
	Height              string     `gorm:"type:varchar(10);column:tinggi_badan" json:"height"`
	Weight              string     `gorm:"type:varchar(10);column:berat_badan" json:"weight"`
	FamilyCardNumber    string     `gorm:"type:varchar(20);column:nomor_kk" json:"family_card_number"`
	FatherBirthInfo     string     `gorm:"type:varchar(255);column:ttl_ayah" json:"father_birth_info"`
	FatherNIK           string     `gorm:"type:varchar(20);column:nik_ayah" json:"father_nik"`
	MotherBirthInfo     string     `gorm:"type:varchar(255);column:ttl_ibu" json:"mother_birth_info"`
	MotherNIK           string     `gorm:"type:varchar(20);column:nik_ibu" json:"mother_nik"`
	ParentsAddress      string     `gorm:"type:text;column:alamat_ortu" json:"parents_address"`
	Hamlet              string     `gorm:"type:varchar(255);column:dusun" json:"hamlet"`
	Village             string     `gorm:"type:varchar(255);column:desa" json:"village"`
	District            string     `gorm:"type:varchar(255);column:kecamatan" json:"district"`
	RegencyCity         string     `gorm:"type:varchar(255);column:kabupaten_kota" json:"regency_city"`
	Province            string     `gorm:"type:varchar(255);column:provinsi" json:"province"`
	Address             string     `gorm:"type:text;column:alamat" json:"address"`
	CreatedAt           time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt           *time.Time `gorm:"index;column:deleted_at" json:"deleted_at"`
	Batch               Batch      `gorm:"foreignKey:BatchID;references:BatchID" json:"batch"`
}

type StudentDataTable struct {
	UserID             int    `gorm:"primaryKey;column:id" json:"id"`
	FullName           string `gorm:"type:varchar(255);column:nama_lengkap" json:"full_name"`
	RegistrationNumber string `gorm:"type:varchar(100);unique;column:no_pendaftaran" json:"registration_number"`
}

// TableName ...
func (Student) TableName() string {
	return "santris"
}
