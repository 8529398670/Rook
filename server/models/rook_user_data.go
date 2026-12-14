package models

import (
	json "encoding/json"
	hex "encoding/hex"
	errors "errors"
	os "os"
	filepath "path/filepath"
	time "time"

	db "rook/server/db"
	encryption "rook/server/encryption"
)

// Rook's own parts of a copy (POST /api/admin/users/{user_id}/copy-from) and
// of a mirror, after the template's themes (user_data.go, mirror.go).
//
//   - pictures: a player's own table pictures (backgrounds.go), each copied
//     as a new picture of the target with its bytes, and kept in step by a
//     mirror. Shared pictures are the instance's, used by everyone, and stay.
//   - preferences: how a player likes to play (bot, auto play and hint
//     levels, the scores and glow switches, partner bot bidding) and their
//     avatar icon and color. Copied only where the target still has what
//     every new player starts with; never mirrored.
//
// Everything at a table is shared with the other players and watchers, so it
// is listed as not copied: tables, the game history, direct messages and the
// lobby chat. The account's permissions (Can invite, hints, undo, reshuffle)
// are an admin's grant, not the player's data, and its sign-in (PIN, two-
// factor, sessions, keys, login and sign-up links) is a credential: none of
// it is registered, so none of it is copied or mirrored.
func init() {
	RegisterUserData( UserData{ Name: "pictures" , Copy: copyPictures , Mirror: picturesMirror{} , Export: exportPictures , Import: importPictures , Left: leftPictures } )
	RegisterUserData( UserData{ Name: "preferences" , Copy: copyPreferences , NotMirrored: settingsNotMirrored , Export: exportPreferences , Import: importPreferences } )
	RegisterUserDataNotCopied( "tables" , "shared with the other players and watchers at the table" )
	RegisterUserDataNotCopied( "games" , "the game history belongs to all four players of each game" )
	RegisterUserDataNotCopied( "direct_messages" , "a conversation between two players, not one player's" )
	RegisterUserDataNotCopied( "lobby_chat" , "the lobby chat is everyone's" )
}

// picturesOf is user's own (not shared) pictures, and how many there are.
func picturesOf( tx *db.Tx , user_id uint64 ) ( result []*Background , err error ) {
	err = tx.ForEach( db.BucketBackgrounds , func() any { return &Background{} } , func( _ []byte , item any ) bool {
		if background := item.( *Background ); background.Shared == false && background.OwnerID == user_id { result = append( result , background ) }
		return true
	} )
	return
}

// copyPictureTx writes a copy of source as owner's, sealed bytes and all,
// and answers it. The file is written now (the bytes are sealed under the
// instance's files key, not a per-picture one, so they are copied as they
// are); undo removes it again. A source whose bytes are missing is
// errPictureMissing.
func copyPictureTx( tx *db.Tx , source *Background , owner_id uint64 , undo func( func() ) ) ( made *Background , err error ) {
	dir := filepath.Join( tx.Store().StorageDir() , backgroundDirName )
	sealed , read_err := os.ReadFile( filepath.Join( dir , source.ID ) )
	if read_err != nil {
		err = errPictureMissing
		return
	}
	duplicate := *source
	duplicate.ID = hex.EncodeToString( encryption.GenerateRandomBytes( 12 ) )
	duplicate.OwnerID = owner_id
	duplicate.Shared = false
	duplicate.CreatedAt = time.Now().UTC()
	if err = os.MkdirAll( dir , 0o700 ); err != nil { return }
	path := filepath.Join( dir , duplicate.ID )
	if err = os.WriteFile( path , sealed , 0o600 ); err != nil { return }
	undo( func() { os.Remove( path ) } )
	if err = tx.Put( db.BucketBackgrounds , []byte( duplicate.ID ) , &duplicate ); err != nil { return }
	made = &duplicate
	return
}

var errPictureMissing = errors.New( "picture bytes missing" )

// copyPictures copies from's own pictures to to, up to the per-player limit
// (the rest are skipped), then points to's themes at the copies: the themes
// part, just before, may have given to from's themes, which name from's
// pictures. A theme left naming a picture to may not use goes back to the
// look underneath, as it does when a picture is deleted. Pictures have no
// names, so nothing clashes. A dry run writes no bytes.
func copyPictures( tx *db.Tx , from *User , to *User , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	theirs , err := picturesOf( tx , from.ID )
	if err != nil { return }
	mine , err := picturesOf( tx , to.ID )
	if err != nil { return }
	room := MaxBackgroundsPerUser - len( mine )
	for _ , picture := range theirs {
		if room <= 0 {
			report.Skipped++
			continue
		}
		if options.DryRun {
			ids.Set( "pictures" , picture.ID , picture.ID )
			report.Copied++
			room--
			continue
		}
		made , copy_err := copyPictureTx( tx , picture , to.ID , options.Undo )
		if errors.Is( copy_err , errPictureMissing ) {
			report.Skipped++
			continue
		}
		if copy_err != nil {
			err = copy_err
			return
		}
		ids.Set( "pictures" , picture.ID , made.ID )
		report.Copied++
		room--
	}
	if options.DryRun { return }
	err = repointThemePictures( tx , to , ids )
	return
}

// repointThemePictures points to's themes at the pictures copied or
// imported just now (the ids map, old picture id to new), and sends a theme
// still naming a picture to may not use back to the look underneath.
func repointThemePictures( tx *db.Tx , to *User , ids *IDMap ) ( err error ) {
	if to.Themes == nil { return }
	usable := map[ string ]bool{}
	err = tx.ForEach( db.BucketBackgrounds , func() any { return &Background{} } , func( _ []byte , item any ) bool {
		if background := item.( *Background ); background.Shared || background.OwnerID == to.ID { usable[ background.ID ] = true }
		return true
	} )
	if err != nil { return }
	themes := make( []Theme , len( to.Themes ) )
	for index , theme := range to.Themes {
		if theme.Table != nil && theme.Table.Image != "" {
			if copied , found := ids.Get( "pictures" , theme.Table.Image ); found {
				table := *theme.Table
				table.Image = copied
				theme.Table = &table
			}
		}
		themes[ index ] = theme
	}
	to.Themes = dropThemePictures( themes , func( id string ) bool { return usable[ id ] } )
	err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( to.ID ) , to )
	return
}

// picturesMirror keeps two players' own pictures in step. A picture never
// changes once made, so a mirror copies new ones and deletes removed ones.
// A side already at the per-player limit takes no more (skipped, tried again
// next sync). Deleting a copy removes its bytes once the sync is kept; a
// theme still naming it shows the look underneath.
type picturesMirror struct{}

func ( picturesMirror ) MirrorFields() ( fields MirrorFields ) {
	fields = MirrorFields{ UserField: "owner_id" , NameField: "-" }
	return
}

func ( picturesMirror ) MirrorList( tx *db.Tx , user *User ) ( records map[ string ]MirrorRecord , err error ) {
	records = map[ string ]MirrorRecord{}
	pictures , err := picturesOf( tx , user.ID )
	if err != nil { return }
	for _ , picture := range pictures {
		record , record_err := pictureRecord( picture )
		if record_err != nil {
			err = record_err
			return
		}
		records[ picture.ID ] = record
	}
	return
}

func pictureRecord( picture *Background ) ( record MirrorRecord , err error ) {
	raw , err := json.Marshal( picture )
	if err != nil { return }
	err = json.Unmarshal( raw , &record )
	return
}

func ( picturesMirror ) MirrorWrite( tx *db.Tx , user *User , id string , record MirrorRecord , sync *MirrorSync ) ( new_id string , stored MirrorRecord , err error ) {
	if id != "" {
		// Pictures do not change: the copy stays as it is.
		existing := &Background{}
		if err = tx.Get( db.BucketBackgrounds , []byte( id ) , existing ); err != nil { return }
		new_id = id
		stored , err = pictureRecord( existing )
		return
	}
	source := &Background{}
	raw , _ := json.Marshal( record )
	if err = json.Unmarshal( raw , source ); err != nil { return }
	mine , err := picturesOf( tx , user.ID )
	if err != nil { return }
	if len( mine ) >= MaxBackgroundsPerUser || ValidBackgroundID( source.ID ) == false {
		err = ErrMirrorSkip
		return
	}
	made , err := copyPictureTx( tx , source , user.ID , sync.Undo )
	if errors.Is( err , errPictureMissing ) { err = ErrMirrorSkip }
	if err != nil { return }
	new_id = made.ID
	stored , err = pictureRecord( made )
	return
}

func ( picturesMirror ) MirrorDelete( tx *db.Tx , user *User , record MirrorRecord , sync *MirrorSync ) ( err error ) {
	var id string
	json.Unmarshal( record[ "id" ] , &id )
	if ValidBackgroundID( id ) == false { return }
	if err = tx.Delete( db.BucketBackgrounds , []byte( id ) ); err != nil { return }
	path := filepath.Join( tx.Store().StorageDir() , backgroundDirName , id )
	sync.After( func() { os.Remove( path ) } )
	return
}

// preferencesRecord is a player's play preferences and avatar, as a copy
// reads them from the source and a bundle carries them.
type preferencesRecord struct {
	BotLevel          string `json:"bot_level,omitempty"`
	AutoPlayLevel     string `json:"auto_play_level,omitempty"`
	HintLevel         string `json:"hint_level,omitempty"`
	PlayerScores      *bool  `json:"player_scores,omitempty"`
	LedGlow           *bool  `json:"led_glow,omitempty"`
	WinGlow           *bool  `json:"win_glow,omitempty"`
	PartnerBotOutbids bool   `json:"partner_bot_outbids,omitempty"`
	Icon              string `json:"icon,omitempty"`
	Color             string `json:"color,omitempty"`
}

func preferencesOf( user *User ) ( record preferencesRecord ) {
	record = preferencesRecord{ BotLevel: user.BotLevel , AutoPlayLevel: user.AutoPlayLevel , HintLevel: user.HintLevel ,
		PlayerScores: user.PlayerScores , LedGlow: user.LedGlow , WinGlow: user.WinGlow ,
		PartnerBotOutbids: user.PartnerBotOutbids , Icon: user.Icon , Color: user.Color }
	return
}

// copyPreferences gives to each of from's play preferences that to has not
// changed from what a new player starts with (the admin's Game settings),
// and from's avatar icon and color when to has none. Counted by preference;
// one to has changed is skipped.
func copyPreferences( tx *db.Tx , from *User , to *User , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	report , err = applyPreferences( tx , preferencesOf( from ) , to )
	return
}

func applyPreferences( tx *db.Tx , from preferencesRecord , to *User ) ( report PartReport , err error ) {
	var settings AppSettings
	err = tx.Get( db.BucketMeta , settingsKey , &settings )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	if err != nil { return }
	fresh := &User{}
	settings.ApplyNewUserDefaults( fresh )
	text := func( mine *string , theirs string , start string ) {
		if theirs == "" || theirs == *mine { return }
		if *mine != start {
			report.Skipped++
			return
		}
		*mine = theirs
		report.Copied++
	}
	flag := func( mine **bool , theirs *bool , start *bool ) {
		if theirs == nil || ( *mine != nil && **mine == *theirs ) { return }
		if *mine != nil && ( start == nil || **mine != *start ) {
			report.Skipped++
			return
		}
		value := *theirs
		*mine = &value
		report.Copied++
	}
	text( &to.BotLevel , from.BotLevel , fresh.BotLevel )
	text( &to.AutoPlayLevel , from.AutoPlayLevel , fresh.AutoPlayLevel )
	text( &to.HintLevel , from.HintLevel , fresh.HintLevel )
	flag( &to.PlayerScores , from.PlayerScores , fresh.PlayerScores )
	flag( &to.LedGlow , from.LedGlow , fresh.LedGlow )
	flag( &to.WinGlow , from.WinGlow , fresh.WinGlow )
	if from.PartnerBotOutbids && to.PartnerBotOutbids == false {
		to.PartnerBotOutbids = true
		report.Copied++
	}
	text( &to.Icon , from.Icon , "" )
	text( &to.Color , from.Color , "" )
	if report.Copied == 0 { return }
	err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( to.ID ) , to )
	return
}
