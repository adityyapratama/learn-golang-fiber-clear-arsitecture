package helper

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"ArthaFreestyle/go-fiber/model/web"
)

func ToUserResponse(user domain.Users) web.UserResponse {
	return web.UserResponse{
		Id:       user.Id,
		Username: user.Username,
	}
}

func ToAlumniResponse(alumni domain.Alumni) web.AlumniResponse {
	return web.AlumniResponse{
		Id:          alumni.Id,
		Nim:         alumni.Nim,
		Nama:        alumni.Nama,
		Jurusan:     alumni.Jurusan,
		Angkatan:    alumni.Angkatan,
		Tahun_lulus: alumni.Tahun_lulus,
		Email:       alumni.Email,
		No_telepon:  alumni.No_telepon,
		Alamat:      alumni.Alamat,
	}
}

func toPekerjaanAlumniResponse(PekerjaanAlumni domain.PekerjaanAlumni) web.PekerjaanAlumniResponse {
	return web.PekerjaanAlumniResponse{
		Id:             PekerjaanAlumni.Id,
		AlumniId:       PekerjaanAlumni.AlumniId,
		NamaPerusahaan: PekerjaanAlumni.NamaPerusahaan,
		PosisiJabatan:  PekerjaanAlumni.PosisiJabatan,
		BidangIndustri: PekerjaanAlumni.BidangIndustri,
		GajiRange:      PekerjaanAlumni.GajiRange,
	}
}
