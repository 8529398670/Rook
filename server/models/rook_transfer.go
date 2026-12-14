package models

import (
	hex "encoding/hex"
	os "os"
	filepath "path/filepath"
	time "time"

	db "rook/server/db"
	encryption "rook/server/encryption"
)

// Rook's own parts in a transfer or a move (transfer.go): pictures and
// preferences. Both belong to one player alone, so both move.
//
//   - pictures: a player's own table pictures go with their bytes inside
//     the record (the app has no files part to carry them), decrypted at the
//     source and sealed again under the target's own key. Import checks each
//     one as an upload is checked (ShrinkBackground), keeps to the
//     per-player limit as a copy does, and points the imported themes at the
//     new pictures. Left removes the pictures and their files at the source.
//     Shared pictures are the instance's, not the player's: they stay, and a
//     theme naming one goes back to the look underneath on the other side.
//   - preferences: one record, applied as a copy applies it (only what the
//     target never changed). They live in the account's own record, which
//     the delete removes, so there is no Left.
//
// tables, games, direct_messages and lobby_chat are shared with other
// players and stay behind (RegisterUserDataNotCopied); the plain delete
// already treats them as it does, so a moved delete adds nothing.

// pictureTransferLine is one picture in a bundle. Data is its JPEG as
// plain bytes; empty when the source's file was missing.
type pictureTransferLine struct {
	ID        string    `json:"id"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	CreatedAt time.Time `json:"created_at"`
	Data      []byte    `json:"data,omitempty"`
}

func exportPictures( tx *db.Tx , user *User , out *PartWriter ) ( err error ) {
	pictures , err := picturesOf( tx , user.ID )
	if err != nil { return }
	key := encryption.SubKey( tx.Store().Root() , encryption.PurposeFiles )
	for _ , picture := range pictures {
		line := pictureTransferLine{ ID: picture.ID , Width: picture.Width , Height: picture.Height , CreatedAt: picture.CreatedAt }
		if sealed , read_err := os.ReadFile( filepath.Join( tx.Store().StorageDir() , backgroundDirName , picture.ID ) ); read_err == nil {
			if plain , open_err := encryption.ChaChaDecryptBytes( key , sealed ); open_err == nil { line.Data = plain }
		}
		if err = out.Write( line ); err != nil { return }
	}
	return
}

// importPictures makes each picture a new one of user's, up to the
// per-player limit (the rest are skipped), then points user's themes at the
// new ones. A picture whose bytes the source did not have is skipped; bytes
// that are not a picture are a bad bundle. A dry run writes no bytes.
func importPictures( tx *db.Tx , user *User , in *PartReader , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	mine , err := picturesOf( tx , user.ID )
	if err != nil { return }
	room := MaxBackgroundsPerUser - len( mine )
	key := encryption.SubKey( tx.Store().Root() , encryption.PurposeFiles )
	dir := filepath.Join( tx.Store().StorageDir() , backgroundDirName )
	line := &pictureTransferLine{}
	for in.Next( line ) {
		if len( line.Data ) == 0 {
			report.Skipped++
			continue
		}
		picture , width , height , shrink_err := ShrinkBackground( line.Data )
		if shrink_err != nil {
			err = BadBundle( "pictures: not a usable picture" )
			return
		}
		if room <= 0 {
			report.Skipped++
			continue
		}
		room--
		if options.DryRun {
			ids.Set( "pictures" , line.ID , line.ID )
			report.Copied++
			continue
		}
		sealed , seal_err := encryption.ChaChaEncryptBytes( key , picture )
		if seal_err != nil {
			err = seal_err
			return
		}
		made := &Background{ ID: hex.EncodeToString( encryption.GenerateRandomBytes( 12 ) ) , OwnerID: user.ID , Width: width , Height: height ,
			Size: len( picture ) , CreatedAt: time.Now().UTC() }
		if err = os.MkdirAll( dir , 0o700 ); err != nil { return }
		path := filepath.Join( dir , made.ID )
		if err = os.WriteFile( path , sealed , 0o600 ); err != nil { return }
		options.Undo( func() { os.Remove( path ) } )
		if err = tx.Put( db.BucketBackgrounds , []byte( made.ID ) , made ); err != nil { return }
		ids.Set( "pictures" , line.ID , made.ID )
		report.Copied++
	}
	if in.Err() != nil || options.DryRun { return }
	err = repointThemePictures( tx , user , ids )
	return
}

// leftPictures removes user's own pictures when the account moved away
// (AUTH-89): the records now, the files once the delete commits. Shared
// pictures stay: they are the instance's.
func leftPictures( tx *db.Tx , user *User ) ( err error ) {
	pictures , err := picturesOf( tx , user.ID )
	if err != nil { return }
	dir := filepath.Join( tx.Store().StorageDir() , backgroundDirName )
	for _ , picture := range pictures {
		if err = tx.Delete( db.BucketBackgrounds , []byte( picture.ID ) ); err != nil { return }
		path := filepath.Join( dir , picture.ID )
		tx.OnCommit( func() { os.Remove( path ) } )
	}
	return
}

func exportPreferences( tx *db.Tx , user *User , out *PartWriter ) ( err error ) {
	err = out.Write( preferencesOf( user ) )
	return
}

// importPreferences applies each record as a copy does. A bundle is checked
// whether or not the account takes the values.
func importPreferences( tx *db.Tx , user *User , in *PartReader , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	record := &preferencesRecord{}
	for in.Next( record ) {
		if ValidNewUserLevel( record.BotLevel ) == false || ValidNewUserLevel( record.AutoPlayLevel ) == false || ValidNewUserLevel( record.HintLevel ) == false ||
			ValidIcon( record.Icon ) == false || ValidColor( record.Color ) == false {
			err = BadBundle( "preferences: not valid preferences" )
			return
		}
		applied , apply_err := applyPreferences( tx , *record , user )
		if apply_err != nil {
			err = apply_err
			return
		}
		report.Copied += applied.Copied
		report.Skipped += applied.Skipped
	}
	return
}
