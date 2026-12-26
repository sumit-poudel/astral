package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/Jeffail/gabs/v2"
	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/starfederation/datastar-go/datastar"
	"github.com/sumit-poudel/astral/internal/db"
	"github.com/sumit-poudel/astral/internal/soc"
	"github.com/sumit-poudel/astral/internal/validator"
)

/*
************************************************************
************************ Socket Handlers *******************
************************************************************
 */

func (app *application) ws(w http.ResponseWriter, r *http.Request) {
	dataTemplate := app.newTemplateData(r)
	acceptOpts := &websocket.AcceptOptions{}
	patterns, err := serverOriginPatterns()
	if err != nil {
		app.logger.Error("invalid SERVER_URL", "error", err)
	} else {
		acceptOpts.OriginPatterns = patterns
	}
	conn, err := websocket.Accept(w, r, acceptOpts)
	if err != nil {
		app.logger.Error("failed to accept websocket connection", "err", err)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	client := soc.NewClient(app.hub, int(dataTemplate.User.Uid), dataTemplate.User.Handle, conn)
	app.hub.Register(client)
	go client.WritePump(ctx)
	client.ReadPump(ctx)
}

func (app *application) getInbox(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)

	dms, err := app.queries.GetDMSidebar(r.Context(), db.GetDMSidebarParams{
		Uid:   data.User.Uid,
		Limit: 30, // to be changed
	})
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	data.DMSidebar = dms

	if err := app.template.InboxRenderer(data).Render(r.Context(), w); err != nil {
		app.logger.Error("failed to render inbox", "error", err)
	}
}

func (app *application) getRoom(w http.ResponseWriter, r *http.Request) {
	var err error
	var signals struct {
		RoomId string `json:"roomid"`
		Offset int64  `json:"offset"`
	}
	if err = datastar.ReadSignals(r, &signals); err != nil || signals.RoomId == "" {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	data := app.newTemplateData(r)

	roomPear, err := app.queries.GetRoomPeer(r.Context(), db.GetRoomPeerParams{Roomid: signals.RoomId, Uid: data.User.Uid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			app.clientError(w, http.StatusForbidden)
			return
		}
		app.serverError(w, r, err)
		return
	}
	data.Messages, err = app.queries.GetRoomMessages(r.Context(), db.GetRoomMessagesParams{
		Roomid: signals.RoomId,
		Ofset:  int32(signals.Offset),
		Lim:    15,
	})
	if err != nil {
		app.serverError(w, r, err)
	}
	sse := datastar.NewSSE(w, r)
	userJson := gabs.New()
	userJson.Set(signals.RoomId, "roomid")
	userJson.Set(signals.Offset+15, "offset")
	userJson.Set(roomPear.Handle, "handle")
	userJson.Set(roomPear.Name, "name")
	if len(data.Messages) < 15 {
		userJson.Set(true, "end")
	}
	sse.MarshalAndPatchSignals(userJson)
	sse.PatchElementTempl(app.template.RoomPanel(data), datastar.WithSelector("#messages"), datastar.WithModeAppend())
}

func (app *application) getProfileRoom(w http.ResponseWriter, r *http.Request) {

}

/*
************************************************************
************************ Upload Handlers *******************
************************************************************
 */

func (app *application) getUpload(w http.ResponseWriter, r *http.Request) {
	dataTemplate := app.newTemplateData(r)
	app.template.UploadRenderer(dataTemplate).Render(r.Context(), w)
}

type uploadForm struct {
	Name                string `form:"name"`
	Description         string `form:"description"`
	Category            string `form:"category"`
	Price               int    `form:"price"`
	Discount            int    `form:"discount"`
	validator.Validator `form:"-"`
}

func (app *application) postUpload(w http.ResponseWriter, r *http.Request) {
	dataTemplate := app.newTemplateData(r)
	uploadForm := &uploadForm{}
	if err := app.decodeMultipartForm(w, r, uploadForm); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			uploadForm.AddFieldError("cover", "*Cover file must be less than 5MB in size.")
			uploadForm.AddFieldError("product", "*Product file must be less than 5MB in size.")
			app.patchFieldErrors(w, r, uploadForm.FieldErrors)
			return
		}
		app.clientError(w, http.StatusUnprocessableEntity)
		return
	}
	cover, coverHeader, coverErr := r.FormFile("cover")
	if coverErr != nil {
		app.clientError(w, http.StatusUnprocessableEntity)
		return
	}
	defer cover.Close()
	product, productHeader, productErr := r.FormFile("product")
	if productErr != nil {
		app.clientError(w, http.StatusUnprocessableEntity)
		return
	}
	defer product.Close()
	uploadForm.CheckField(uploadForm.ValidateUploadFile(coverHeader), "cover", "*Cover file must be a valid image file (JPEG, PNG).")
	uploadForm.CheckField(uploadForm.ValidateUploadFile(productHeader), "product", "*Product file must be a valid image file (JPEG, PNG).")
	uploadForm.CheckField(uploadForm.NotBlank(uploadForm.Name), "name", "*Name cannot be empty.")
	uploadForm.CheckField(uploadForm.NotBlank(uploadForm.Category), "category", "*Category cannot be empty.")
	uploadForm.CheckField(uploadForm.IsValidCategory(uploadForm.Category), "category", "*Invalid category selected!")
	uploadForm.CheckField(uploadForm.NotBlank(uploadForm.Description), "description", "*Description cannot be empty.")
	uploadForm.CheckField(uploadForm.Matches(uploadForm.Name, validator.NameRx), "name", "*Name must contain only letters, numbers, and spaces.")
	uploadForm.CheckField(uploadForm.Price >= 0 && uploadForm.Price <= math.MaxInt32, "price", "*Price must be greater than or equal to zero.")
	uploadForm.CheckField(uploadForm.Discount >= 0 && uploadForm.Discount <= 100, "discount", "*Discount must be between 0 and 100.")
	if !uploadForm.IsValid() {
		app.patchFieldErrors(w, r, uploadForm.FieldErrors)
		return
	}

	productName := app.trimString(uploadForm.Name)
	if err := uploadForm.CheckFieldWithErr(func() (bool, error) {
		taken, err := app.queries.ProductNameTaken(r.Context(), db.ProductNameTakenParams{
			Pname:    productName,
			SellerID: dataTemplate.User.Uid,
		})
		return !taken, err
	}, "name", "*Product name already exists."); err != nil {
		app.serverError(w, r, err)
		return
	}
	if !uploadForm.IsValid() {
		app.patchFieldErrors(w, r, uploadForm.FieldErrors)
		return
	}
	id := uuid.NewString()
	coverCT := coverHeader.Header.Get("Content-Type")
	productCT := productHeader.Header.Get("Content-Type")
	coverKey := fmt.Sprintf("covers/%d/%s%s", dataTemplate.User.Uid, id, extFor(coverCT))
	productKey := fmt.Sprintf("%d/%s%s", dataTemplate.User.Uid, id, extFor(productCT))

	if coverErr := app.bucket.UploadFile(r.Context(), os.Getenv("S3_BUCKET_PUBLIC"), coverKey, coverCT, cover); coverErr != nil {
		app.logger.Error("failed to upload cover", "err", coverErr)
		app.serverError(w, r, coverErr)
		return
	}
	if productErr := app.bucket.UploadFile(r.Context(), os.Getenv("S3_BUCKET_PRIVATE"), productKey, productCT, product); productErr != nil {
		rollBackErr := app.bucket.DeleteFile(r.Context(), os.Getenv("S3_BUCKET_PUBLIC"), coverKey)
		if rollBackErr != nil {
			app.logger.Error("failed to rollback cover upload", "err", rollBackErr)
		}
		app.logger.Error("failed to upload product", "err", productErr)
		app.serverError(w, r, productErr)
		return
	}
	categoryID, _ := strconv.Atoi(uploadForm.Category)
	if insertErr := app.queries.InsertProduct(r.Context(), db.InsertProductParams{Pname: productName, Product: productKey, Cover: coverKey, Description: app.trimString(uploadForm.Description), SellerID: dataTemplate.User.Uid, Price: int32(uploadForm.Price), Discount: int32(uploadForm.Discount), CategoryID: int32(categoryID)}); insertErr != nil {
		rollBackErr1 := app.bucket.DeleteFile(r.Context(), os.Getenv("S3_BUCKET_PUBLIC"), coverKey)
		if rollBackErr1 != nil {
			app.logger.Error("failed to rollback cover upload", "err", rollBackErr1)
		}
		rollBackErr2 := app.bucket.DeleteFile(r.Context(), os.Getenv("S3_BUCKET_PRIVATE"), productKey)
		if rollBackErr2 != nil {
			app.logger.Error("failed to rollback product upload", "err", rollBackErr2)
		}
		app.serverError(w, r, insertErr)
		return
	}
	sse := datastar.NewSSE(w, r)
	sse.ExecuteScript(`
		    window.location = "/"
			`)
}

type searchSignals struct {
	Search string `json:"search"`
}

/*
************************************************************
******************** suggestion Handlers *******************
************************************************************
 */

// placeholder until there is a real search query in internal/db
var suggestionPool = []string{
	"logos",
	"logo design",
	"posters",
	"icons",
	"icon sets",
	"templates",
	"brandkits",
	"typefaces",
	"illustrations",
	"3d objects",
}

// lowercased copy so matching does not re-allocate on every keystroke
var suggestionIndex = func() []string {
	index := make([]string, len(suggestionPool))
	for i, suggestion := range suggestionPool {
		index[i] = strings.ToLower(suggestion)
	}
	return index
}()

func (app *application) getSuggestions(w http.ResponseWriter, r *http.Request) {
	var signals searchSignals
	if err := datastar.ReadSignals(r, &signals); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	query := strings.TrimSpace(signals.Search)
	needle := strings.ToLower(query)

	suggestions := make([]string, 0, 6)
	if needle != "" {
		for i, suggestion := range suggestionIndex {
			if strings.Contains(suggestion, needle) {
				suggestions = append(suggestions, suggestionPool[i])
				if len(suggestions) == 6 {
					break
				}
			}
		}
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElementTempl(
		app.template.SearchSuggestions(query, suggestions),
		datastar.WithSelector("#search-suggestions"),
		datastar.WithMode(datastar.ElementPatchModeInner),
	); err != nil {
		app.logger.Error("suggestions patch failed", "err", err)
	}
}

/*
************************************************************
********************** Index Handlers **********************
************************************************************
 */

// best shit i can think of rn...
func (app *application) getIndex(w http.ResponseWriter, r *http.Request) {
	dataTemplate := app.newTemplateData(r)
	products, err := app.queries.GetProducts(r.Context(), db.GetProductsParams{Limit: 10, Offset: 0})
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	dataTemplate.Products = products
	app.template.InderRenderer(dataTemplate).Render(r.Context(), w) // <-- perfection ( ˘͈ ᵕ ˘͈♡)
}

/*
************************************************************
********************** profile Handlers **********************
************************************************************
 */

func (app *application) profile(w http.ResponseWriter, r *http.Request) {
	handel := r.PathValue("handel")
	dataTemplate := app.newTemplateData(r)
	userProfilePublic, err := app.queries.GetPublicProfile(r.Context(), handel)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			app.notFound(w, r)
			return
		}
		app.serverError(w, r, err)
		return
	}
	isOwned := strings.Compare(handel, dataTemplate.User.Handle) == 0
	dataTemplate.UserProfile.PublicProfileInfo = userProfilePublic

	dataTemplate.UserProfile.IsOwned = isOwned
	if !isOwned {
		roomId, err := app.queries.GetDMRoomBetweenUsers(r.Context(), db.GetDMRoomBetweenUsersParams{Uid: dataTemplate.User.Uid, Uid_2: userProfilePublic.Uid})
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				app.serverError(w, r, err)
				return
			}
			dataTemplate.UserProfile.RoomID = ""
		}
		dataTemplate.UserProfile.RoomID = roomId
	}
	app.template.ProfileRenderer(dataTemplate).Render(r.Context(), w)
}

func (app *application) getEditProfile(w http.ResponseWriter, r *http.Request) {
	dataTemplate := app.newTemplateData(r)
	userProfilePublic, err := app.queries.GetPublicProfile(r.Context(), dataTemplate.User.Handle)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	if userProfilePublic.Uid != dataTemplate.User.Uid {
		w.WriteHeader(http.StatusForbidden)
		app.clientError(w, http.StatusForbidden)
		return
	}
	dataTemplate.UserProfile.PublicProfileInfo = userProfilePublic
	app.template.EditProfileRenderer(dataTemplate).Render(r.Context(), w)
}

type editProfileForm struct {
	Name                string `form:"name"`
	Handle              string `form:"handle"`
	Bio                 string `form:"bio"`
	validator.Validator `form:"-"`
}

func (app *application) postEditProfile(w http.ResponseWriter, r *http.Request) {
	dataTemplate := app.newTemplateData(r)
	editForm := &editProfileForm{}
	if err := app.decodeForm(r, editForm); err != nil {
		app.clientError(w, http.StatusUnprocessableEntity)
		return
	}

	editForm.Name = app.trimString(editForm.Name)
	editForm.Handle = app.trimString(editForm.Handle)
	editForm.Bio = app.trimString(editForm.Bio)

	editForm.CheckField(editForm.NotBlank(editForm.Name), "name", "*Name cannot be empty.")
	editForm.CheckField(editForm.Matches(editForm.Name, validator.NameRx), "name", "*Name must contain only letters, numbers, and spaces.")
	editForm.CheckField(editForm.NotBlank(editForm.Handle), "handle", "*Handle cannot be empty.")
	editForm.CheckField(len(editForm.Bio) <= 160, "bio", "*Bio cannot exceed 160 characters.")
	if !editForm.IsValid() {
		app.patchFieldErrors(w, r, editForm.FieldErrors)
		return
	}

	taken, err := app.queries.HandleTakenByOther(r.Context(), db.HandleTakenByOtherParams{
		Handle: editForm.Handle,
		Uid:    dataTemplate.User.Uid,
	})
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	editForm.CheckField(!taken, "handle", "*Handle already exists!")
	if !editForm.IsValid() {
		app.patchFieldErrors(w, r, editForm.FieldErrors)
		return
	}

	if err := app.queries.UpdateProfile(r.Context(), db.UpdateProfileParams{
		Name:   editForm.Name,
		Handle: editForm.Handle,
		Bio:    editForm.Bio,
		Uid:    dataTemplate.User.Uid,
	}); err != nil {
		app.serverError(w, r, err)
		return
	}

	sse := datastar.NewSSE(w, r)
	sse.ExecuteScript(`
		window.location = ` + strconv.Quote("/"+editForm.Handle))
}

/*
************************************************************
********************** 404 Handlers ************************
************************************************************
 */

func (app *application) notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	if err := app.template.NotFoundRenderer(app.newTemplateData(r)).Render(r.Context(), w); err != nil {
		app.logger.Error("not found page render failed", "err", err)
	}
}

/*
************************************************************
********************** product Handlers **********************
************************************************************
 */

func (app *application) getProducts(w http.ResponseWriter, r *http.Request) {
	var limit int
	var offset int
	var err error
	handle := r.PathValue("handle")
	if handle == "" {
		app.clientError(w, http.StatusBadRequest)
	}
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	if limit, err = strconv.Atoi(limitStr); err != nil {
	}
	if offset, err = strconv.Atoi(offsetStr); err != nil {

	}
	app.logger.Debug("handle limit offset", "handle", handle, "limit", limit, "offset", offset)
	product, err := app.queries.GetUserProducts(r.Context(), db.GetUserProductsParams{Handle: handle, Limit: int32(limit), Offset: int32(offset)})
	app.logger.Debug("product len", "product lent", len(product))
	if err != nil {
		app.clientError(w, http.StatusInternalServerError)
	}
	app.template.UserProductGrid(product).Render(r.Context(), w)
}

func (app *application) getProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	intID, err := strconv.Atoi(id)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}
	if intID < 1 || intID > math.MaxInt32 {
		app.clientError(w, http.StatusBadRequest)
		return
	}
	dataTemplate := app.newTemplateData(r)
	dataTemplate.Product, _ = app.queries.GetProduct(r.Context(), int32(intID))
	app.template.ProductRenderer(dataTemplate).Render(r.Context(), w)
}

/*
************************************************************
********************** Authentication **********************
************************************************************
 */

func (app *application) getLogin(w http.ResponseWriter, r *http.Request) {
	app.template.LoginRenderer().Render(r.Context(), w)
}

func (app *application) getSignup(w http.ResponseWriter, r *http.Request) {
	app.template.SignupRenderer().Render(r.Context(), w)
}

// signup ko lagi
// signup ko handler k
type userSignupForm struct {
	Name                string   `form:"name"`
	Handle              string   `form:"handle"`
	Email               string   `form:"email"`
	Password            string   `form:"password"`
	PasswordRepeat      string   `form:"repeat-password"`
	Category            []string `form:"category"`
	CategoryInt         []int    `form:"-"`
	validator.Validator `form:"-"`
}

func (app *application) postSignup(w http.ResponseWriter, r *http.Request) {
	signupForm := &userSignupForm{}

	if err := app.decodeForm(r, signupForm); err != nil {
		app.clientError(w, http.StatusUnprocessableEntity)
		return
	}
	// validation suru vayo yo bata
	signupForm.CheckField(signupForm.NotBlank(signupForm.Email), "Email", "*Email cant be empty!")
	signupForm.CheckField(signupForm.Matches(signupForm.Email, validator.EmailRx), "Email", "*Email address not valid!")
	signupForm.CheckField(signupForm.NotBlank(signupForm.Handle), "Handle", "*Handle cant be empty!")
	signupForm.CheckField(signupForm.NotBlank(signupForm.Name), "Name", "*Name cant be empty!")
	signupForm.CheckField(signupForm.Matches(signupForm.Name, validator.NameRx), "Name", "*Name must contain only letters, numbers, and spaces!")
	signupForm.CheckField(signupForm.NotEmpty(signupForm.Category), "Category", "*Select three categories!")
	signupForm.CheckField(signupForm.Matches(signupForm.Password, validator.PasswordLengthRx), "Password", "*Password must be 10char long!")
	signupForm.CheckField(signupForm.Matches(signupForm.Password, validator.UppercaseRx), "Password", "*Password must be have uppercase!")
	signupForm.CheckField(signupForm.Matches(signupForm.Password, validator.NumberRx), "Password", "*Password must be have number!")
	signupForm.CheckField(signupForm.Matches(signupForm.Password, validator.SpecialCharRx), "Password", "*Password must be have special character!")
	signupForm.CheckField(strings.Compare(signupForm.Password, signupForm.PasswordRepeat) == 0, "Password", "*Password and repeat password must match!")
	for _, category := range signupForm.Category {
		signupForm.CheckField(signupForm.IsValidCategory(category), "Category", "*Invalid category selected!")
	}
	if !signupForm.IsValid() {
		app.patchFieldErrors(w, r, signupForm.FieldErrors)
		return
	}
	check, err := app.queries.CheckUserExists(r.Context(), db.CheckUserExistsParams{Email: signupForm.Email, Handle: signupForm.Handle})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			app.serverError(w, r, err)
			return
		}
	}
	signupForm.CheckField(!check.HandleExists, "Handle", "*Handle already exists!")
	signupForm.CheckField(!check.EmailExists, "Email", "*Email already exists!")
	if !signupForm.IsValid() {
		app.patchFieldErrors(w, r, signupForm.FieldErrors)
		return
	}

	// after validation
	tx, errTx := app.pgxPool.Begin(r.Context())
	defer tx.Rollback(r.Context())
	qtx := app.queries.WithTx(tx)
	if errTx != nil {
		app.serverError(w, r, errTx)
		return
	}
	id, err := qtx.SignupUser(r.Context(), db.SignupUserParams{Name: signupForm.Name, Handle: signupForm.Handle, Email: signupForm.Email, Password: signupForm.Password})
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	for _, category := range signupForm.Category {
		categoryID, _ := strconv.Atoi(category)
		qtx.AddUserCategory(r.Context(), db.AddUserCategoryParams{Uid: id, CategoryID: int32(categoryID)})
	}
	tx.Commit(r.Context())
	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	app.sessionManager.Put(r.Context(), "authenticatedUserID", id)
	app.sessionManager.Put(r.Context(), "authenticatedUserName", signupForm.Name)
	if err := app.manualSaveSession(w, r); err != nil {
		app.serverError(w, r, err)
		return
	}
	sse := datastar.NewSSE(w, r)
	sse.ExecuteScript(`
		    window.location = "/"
			`)
}

// login ko lagi
// login ko handler k
type userLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (app *application) postLogin(w http.ResponseWriter, r *http.Request) {
	loginForm := &userLoginForm{}
	if err := app.decodeForm(r, loginForm); err != nil {
		app.clientError(w, http.StatusUnprocessableEntity)
		return
	}
	loginForm.CheckField(loginForm.NotBlank(loginForm.Email), "Email", "*Email cant be empty")
	loginForm.CheckField(loginForm.Matches(loginForm.Email, validator.EmailRx), "Email", "*Email address not valid!")
	loginForm.CheckField(loginForm.NotBlank(loginForm.Password), "Password", "*Password cant be empty")
	if !loginForm.IsValid() {
		app.patchFieldErrors(w, r, loginForm.FieldErrors)
		return
	}

	user, err := app.queries.LoginUser(r.Context(), loginForm.Email)
	switch {
	case err != nil:
		if errors.Is(err, pgx.ErrNoRows) {
			loginForm.AddFieldError("Email", "*Email not found!")
		} else {
			app.serverError(w, r, err)
			return
		}
	case user.Password != loginForm.Password:
		loginForm.AddFieldError("Password", "password incorrect!")
	}
	if !loginForm.IsValid() {
		app.patchFieldErrors(w, r, loginForm.FieldErrors)
		return
	}

	if err := app.sessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}
	app.sessionManager.Put(r.Context(), "authenticatedUserID", user.Uid)
	if err := app.manualSaveSession(w, r); err != nil {
		app.serverError(w, r, err)
		return
	}
	sse := datastar.NewSSE(w, r)
	sse.ExecuteScript(`
    window.location = "/"
	`)
}

func (app *application) logOut(w http.ResponseWriter, r *http.Request) {
	err := app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")

	if err := app.manualSaveSession(w, r); err != nil {
		app.serverError(w, r, err)
		return
	}

	sse := datastar.NewSSE(w, r)
	sse.ExecuteScript(`
		window.location = "/"
	`)
}
