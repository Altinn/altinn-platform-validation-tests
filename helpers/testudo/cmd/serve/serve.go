// Package serve is testudo serve: the find commands as an HTTP API. Each
// command is an endpoint, and its flags are query parameters with the same
// names. The handlers are written out in full rather than sharing a generic
// one, so each can be read on its own next to the command it mirrors. It is
// only in the full build of testudo.
package serve

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/clients"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// NewCmd is testudo serve.
func NewCmd() *cobra.Command {
	var (
		addr        string
		corsOrigins []string
		pathPrefix  string
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the find commands as an HTTP API",
		Long: `Serve the find commands as an HTTP API:

  GET /find/persons          same as testudo find persons
  GET /find/organizations    same as testudo find organizations
  GET /find/roles            same as testudo find roles
  GET /options               the environments, columns and lists the web page offers
  GET /metrics               the metrics for Prometheus, such as testudo_http_requests_total
  GET /openapi.json          the OpenAPI document of the API, made from this code

The query parameters are the flags of the command, with the same names and
values, e.g. ?env=at23&count=5&unit-type=ENK. Lists can be comma-separated or
repeated, and a boolean without a value is true (?subunits). --out is not
available.

The response is CSV unless format=json (or json) or format=text is given.
Errors are JSON with an "error" field: 400 for invalid parameters, 404 when
nothing was found, and 502 when Tenor or Register fails.

The web page in helpers/testudo-web is served from elsewhere. Give its origin
with --cors-origin, so the browser lets it read the responses.

Behind a proxy that passes on a path prefix of its own, such as /api from
Azure Static Web Apps, give the prefix with --path-prefix: the endpoints are
then /api/find/persons and so on, and paths without it are not found.`,
		Example: `  testudo serve
  testudo serve --addr :8080
  testudo serve --cors-origin http://localhost:8081
  testudo serve --addr :8080 --path-prefix /api
  curl "localhost:8080/find/persons?env=at23&count=3"
  curl "localhost:8080/find/organizations?env=at23&count=5&unit-type=ENK&columns=organisasjonsnummer,externalRoles.to.party.personIdentifier"
  curl "localhost:8080/find/roles?env=tt02&organisasjonsnummer=310343013"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, origin := range corsOrigins {
				if err := validateOrigin(origin); err != nil {
					return err
				}
			}
			if err := validatePathPrefix(pathPrefix); err != nil {
				return err
			}
			// Tenor is set up once, so a missing Maskinporten key stops the
			// server at start rather than failing every request.
			c, err := clients.NewTenor()
			if err != nil {
				return err
			}
			s := &server{
				tenor:       c,
				registers:   map[string]*register.Client{},
				log:         cmd.ErrOrStderr(),
				corsOrigins: corsOrigins,
				pathPrefix:  pathPrefix,
				metrics:     newServeMetrics(),
			}
			return s.listen(cmd.Context(), addr)
		},
	}

	cmd.Flags().StringVar(
		&addr, "addr", "localhost:8080",
		"Address to listen on, e.g. :8080 for all network interfaces",
	)
	cmd.Flags().StringSliceVar(
		&corsOrigins, "cors-origin", nil,
		"Origin of a web page that may read the responses, e.g. https://testudo.example.net (comma-separated or repeated for several)",
	)
	cmd.Flags().StringVar(
		&pathPrefix, "path-prefix", "",
		"Path the endpoints are served under, e.g. /api for /api/find/persons",
	)

	return cmd
}

// server answers the API requests. The clients keep their tokens, so they are
// made once: Tenor at start, and Register the first time an environment is
// asked for.
type server struct {
	tenor *tenor.Client
	log   io.Writer
	// corsOrigins are the origins of web pages that may read the responses.
	corsOrigins []string
	// pathPrefix, such as /api, is in front of every endpoint, or empty.
	pathPrefix string
	metrics    *serveMetrics

	mu        sync.Mutex
	registers map[string]*register.Client
}

// handler routes the endpoints to their handlers, and counts the requests.
func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /find/persons", s.findPersons)
	mux.HandleFunc("GET /find/organizations", s.findOrganizations)
	mux.HandleFunc("GET /find/roles", s.findRoles)
	mux.HandleFunc("GET /options", s.options)
	mux.Handle(metricsPattern, s.metrics.handler())
	mux.HandleFunc("GET /openapi.json", s.openAPI)
	return s.stripPathPrefix(s.metrics.count(s.allowOrigins(mux)))
}

// stripPathPrefix takes s.pathPrefix off the path before next routes and
// counts the request, so the endpoints and the handler label of the metric are
// the same with and without a prefix. A path outside the prefix is not found.
func (s *server) stripPathPrefix(next http.Handler) http.Handler {
	if s.pathPrefix == "" {
		return next
	}
	strip := http.StripPrefix(s.pathPrefix, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// StripPrefix alone would also take /api off /apifoo.
		if !strings.HasPrefix(r.URL.Path, s.pathPrefix+"/") {
			http.NotFound(w, r)
			return
		}
		strip.ServeHTTP(w, r)
	})
}

// validatePathPrefix checks that prefix is empty or a path such as /api, which
// starts with a slash and does not end with one.
func validatePathPrefix(prefix string) error {
	if prefix == "" {
		return nil
	}
	if !strings.HasPrefix(prefix, "/") || strings.HasSuffix(prefix, "/") || strings.ContainsAny(prefix, "?#") {
		return fmt.Errorf("%w: --path-prefix %q must be a path such as /api, which starts with a slash and does not end with one", errs.Invalid, prefix)
	}
	return nil
}

// allowOrigins lets a web page from one of s.corsOrigins read the responses.
// The page sends plain GETs without headers of its own, so the browser sends
// them without asking first (no preflight), and only needs
// Access-Control-Allow-Origin on the response.
func (s *server) allowOrigins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && slices.Contains(s.corsOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		// The header depends on the origin, so a cache must not give one
		// origin's response to another.
		w.Header().Add("Vary", "Origin")
		next.ServeHTTP(w, r)
	})
}

// validateOrigin checks that origin is what a browser sends in the Origin
// header, scheme and host only, since anything else would never match.
func validateOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("%w: --cors-origin %q must be a scheme and host, e.g. https://testudo.example.net, without a path or trailing slash", errs.Invalid, origin)
	}
	return nil
}

// formOptions are the choices the web page offers, so the lists are not
// repeated in JavaScript.
//
// @Description	The choices of the web page: the environments, and for each find endpoint its columns and the values of its query parameters.
type formOptions struct {
	Environments  []string            `json:"environments"`
	DefaultEnv    string              `json:"defaultEnv"`
	Persons       personOptions       `json:"persons"`
	Organizations organizationOptions `json:"organizations"`
	Roles         commandOptions      `json:"roles"`
} // @name Options

// commandOptions are the CSV columns of a find command.
type commandOptions struct {
	Columns        []string `json:"columns"`
	DefaultColumns []string `json:"defaultColumns"`
	// ColumnSources are where each column's value comes from, Tenor or
	// Register, so the page can group them.
	ColumnSources map[string]string `json:"columnSources"`
} // @name CommandOptions

// newCommandOptions are the options of a command with these columns.
func newCommandOptions(columns, defaultColumns []string) commandOptions {
	return commandOptions{
		Columns:        columns,
		DefaultColumns: defaultColumns,
		ColumnSources:  finder.ColumnSources(columns),
	}
}

// personOptions are the choices for testudo find persons, under the flags'
// names.
type personOptions struct {
	commandOptions
	Personstatus []string `json:"personstatus"`
	Verge        []string `json:"verge"`
} // @name PersonOptions

// organizationOptions are the choices for testudo find organizations, under
// the flags' names.
type organizationOptions struct {
	commandOptions
	UnitTypes     []string          `json:"unitTypes"`
	UnitTypeNames map[string]string `json:"unitTypeNames"`
	// DefaultUnitType is searched when no unit type is chosen, and no role
	// either.
	DefaultUnitType string   `json:"defaultUnitType"`
	Role            []string `json:"role"`
	// RoleByUnitType are the roles persons have in organizations of each unit
	// type in Tenor, so the page only offers those.
	RoleByUnitType map[string][]string `json:"roleByUnitType"`
	Rolleinnehaver []string            `json:"rolleinnehaver"`
	// RoleByRolleinnehaver are the roles persons have in the organizations
	// that hold each role in --rolleinnehaver in Tenor, so the page only
	// offers those.
	RoleByRolleinnehaver map[string][]string `json:"roleByRolleinnehaver"`
} // @name OrganizationOptions

// options is GET /options: the environments, columns and lists the web page
// builds its form from.
//
// @Summary		The choices of the web page
// @Description	The environments, the columns of each find endpoint with the source of each, and the values the query parameters take, which the web page builds its form from.
// @Id				GetOptions
// @Tags			Options
// @Produce		json
// @Success		200	{object}	formOptions	"The choices."
// @Router			/options [get]
func (s *server) options(w http.ResponseWriter, r *http.Request) {
	personRoles := make([]string, len(parties.PersonRoles))
	for i, role := range parties.PersonRoles {
		personRoles[i] = role.Name
	}
	organizationRoles := make([]string, len(parties.OrganizationRoles))
	for i, role := range parties.OrganizationRoles {
		organizationRoles[i] = role.Name
	}
	vergeRoles := make([]string, len(parties.VergeRoles))
	for i, role := range parties.VergeRoles {
		vergeRoles[i] = role.Name
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(formOptions{
		Environments: config.Environments,
		DefaultEnv:   config.DefaultEnv,
		Persons: personOptions{
			commandOptions: newCommandOptions(finder.PersonColumns, finder.DefaultPersonColumns),
			Personstatus:   []string{tenor.PersonstatusBosatt, tenor.PersonstatusDoed},
			Verge:          vergeRoles,
		},
		Organizations: organizationOptions{
			commandOptions:       newCommandOptions(finder.OrganizationColumns, finder.DefaultOrganizationColumns),
			UnitTypes:            parties.UnitTypes,
			UnitTypeNames:        parties.UnitTypeNames,
			DefaultUnitType:      parties.DefaultUnitType,
			Role:                 personRoles,
			RoleByUnitType:       parties.PersonRolesByUnitType,
			Rolleinnehaver:       organizationRoles,
			RoleByRolleinnehaver: parties.PersonRolesByOrganizationRole,
		},
		Roles: newCommandOptions(finder.RoleColumns, finder.DefaultRoleColumns),
	})
}

// listen serves on addr until ctx is done or the process gets Ctrl+C or
// SIGTERM, which is how Kubernetes stops a pod. It then stops taking new
// requests and waits up to 10 seconds for the ones it is answering.
func (s *server) listen(ctx context.Context, addr string) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              addr,
		Handler:           s.handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	fmt.Fprintf(s.log, "Listening on %s: GET %[2]s/find/persons, GET %[2]s/find/organizations, GET %[2]s/find/roles, GET %[2]s/options, GET %[2]s/metrics and GET %[2]s/openapi.json\n", addr, s.pathPrefix)
	if len(s.corsOrigins) > 0 {
		fmt.Fprintf(s.log, "Web pages from %s may read the responses\n", strings.Join(s.corsOrigins, ", "))
	}
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	// ListenAndServe returns as soon as Shutdown starts, so wait for it to
	// finish the requests in flight before the process exits.
	<-shutdownDone
	return nil
}

// registerClient gives the Register client for env, and makes it the first
// time env is asked for.
func (s *server) registerClient(env string) (*register.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if reg, ok := s.registers[env]; ok {
		return reg, nil
	}
	reg, err := clients.NewRegister(env)
	if err != nil {
		return nil, err
	}
	s.registers[env] = reg
	return reg, nil
}

// findPersons is GET /find/persons. The query parameters are the flags of
// testudo find persons: count, kql, personstatus, verge, name, json, env,
// format and columns.
//
// @Summary		Find test persons
// @Description	Same as testudo find persons: persons in Folkeregisteret in Tenor who exist in Register in the environment, or with verge the verges with roles from the same person.
// @Id				FindPersons
// @Tags			Find
// @Param			count			query	int			false	"Number of persons to find."	minimum(1)	maximum(1000)	default(1)
// @Param			kql				query	string		false	"Custom KQL for Folkeregisteret in Tenor (default: personstatus bosatt, 18 or older). Not with personstatus or verge."
// @Param			personstatus	query	string		false	"personstatus in Folkeregisteret: bosatt, or doed for persons who are dead in Folkeregisteret and Register (default: bosatt). Not with kql or verge."	Enums(bosatt, doed)
// @Param			verge			query	[]string	false	"Find verges with these roles from the same person (source cra in Register), with the person in externalRoles.from. Comma-separated, repeated, or both."	Enums(bank-representasjon-dagligbank, bank-ta-opp-lan-kreditter, forsikringsselskap-forvalte-forsikringsavtaler, helfo-fastlege, helfo-refusjon-privatpersoner, husbanken-bostotte, husbanken-startlan, inkassoselskap-inkassoavtaler, kartverket-arv-privat-skifte-uskifte, kartverket-avtaler-rettigheter, kartverket-endring-eiendom, kartverket-kjop-eiendom, kartverket-laneopptak, kartverket-salg-fast-eiendom-borettslagsandel, kartverket-sletting, kommune-bygg-eiendom, kommune-helse-omsorg, kommune-skatt-avgift, kommune-skole-utdanning, kommune-sosiale-tjenester, kredittvurderingsselskap-kredittsperre, namsmannen-gjeldsordning, namsmannen-tvangsfullbyrdelse, namsmannen-tvangsfullbyrdelse-forliksradet, nav-arbeid, nav-familie, nav-hjelpemidler, nav-pensjon, nav-sosiale-tjenester, ovrige-avslutning-husleiekontrakter, ovrige-disponere-inntekter-dekke-utgifter, ovrige-inngaelse-husleiekontrakter, ovrige-kjop-leie-varer-tjenester, ovrige-salg-losore-storre-verdi, pasientreiser-refusjon-pasientreiser, skatteetaten-endre-postadresse, skatteetaten-innkreving, skatteetaten-innkreving-tvangsfullbyrdelse, skatteetaten-melde-flytting, skatteetaten-skatt, statens-innkrevingssentral-gjeldsordning-betalingsavtaler, statsforvalter-soke-om-samtykke-disposisjon, tingretten-begjaere-skifte-uskiftebo, tingretten-begjaere-uskifte, tingretten-privat-skifte-dodsbo)
// @Param			name	query	bool		false	"Add the name (displayName in Register) next to the fødselsnummer, with format=text. Without a value, as in ?name, it is true."	default(false)
// @Param			json	query	bool		false	"Answer with JSON, the same as format=json: each person's document in Folkeregisterperson from Tenor, with the party in Register under party. Without a value, as in ?json, it is true."	default(false)
// @Param			env		query	string		false	"Environment: the section of the config file testudo serve reads, and the Register it asks (default: at23)."	Enums(tt02, at22, at23, yt01)
// @Param			format	query	string		false	"The format of the response: csv, json, or text as the command prints it (default: csv, or json with json)."	Enums(csv, json, text)
// @Param			columns			query	string		false	"Comma-separated columns with format=csv (default: party.personIdentifier,party.user.userId,party.partyId,party.partyUuid). A column is the path to its value in the JSON, e.g. externalRoles.from.party.partyUuid. GET /options lists the columns. One of the externalRoles is picked with its role identifier or its index in brackets, e.g. externalRoles[nav-pensjon].from.party.personIdentifier."
// @Produce		json
// @Success		200	{array}		parties.Person	"The persons, one per row in CSV."
// @Failure		400	{object}	errorBody	"A query parameter is unknown, or has a value it cannot have."
// @Failure		404	{object}	errorBody	"Nothing was found."
// @Failure		500	{object}	errorBody	"testudo serve failed."
// @Failure		502	{object}	errorBody	"Tenor or Register failed, or answered with what testudo serve did not expect."
// @Produce		json,text/csv,plain
// @Router			/find/persons [get]
func (s *server) findPersons(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(s.log, "%s %s\n", r.Method, r.URL)
	query := r.URL.Query()

	if err := onlyParameters(query, "/find/persons"); err != nil {
		writeError(w, err)
		return
	}

	count, err := intParameter(query, "count", 1)
	if err != nil {
		writeError(w, err)
		return
	}
	name, err := boolParameter(query, "name")
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOutput, err := boolParameter(query, "json")
	if err != nil {
		writeError(w, err)
		return
	}

	// The API answers CSV unless told otherwise, where the command prints
	// text. json=true still gives JSON, as --json does.
	format := query.Get("format")
	if format == "" && !jsonOutput {
		format = output.FormatCSV
	}

	opts := &finder.PersonsOptions{
		Count:        count,
		KQL:          query.Get("kql"),
		Personstatus: query.Get("personstatus"),
		Verge:        listParameter(query, "verge"),
		Name:         name,
		JSONOutput:   jsonOutput,
		Env:          cmp.Or(query.Get("env"), config.DefaultEnv),
		Output: output.Options{
			Format:  format,
			Columns: query.Get("columns"),
		},
	}

	if err := opts.Validate(); err != nil {
		writeError(w, err)
		return
	}
	if err := opts.Output.Validate(opts.JSONOutput, finder.PersonColumns, finder.DefaultPersonColumns); err != nil {
		writeError(w, err)
		return
	}
	reg, err := s.registerClient(opts.Env)
	if err != nil {
		writeError(w, err)
		return
	}

	// The result is collected first, so an error halfway still gets an error
	// status rather than half a response.
	var out bytes.Buffer
	if err := finder.RunPersons(r.Context(), s.tenor, reg, &out, s.log, opts); err != nil {
		writeError(w, err)
		return
	}
	writeResult(w, opts.Output.EffectiveFormat(opts.JSONOutput), out.Bytes())
}

// findOrganizations is GET /find/organizations. The query parameters are the
// flags of testudo find organizations: count, unit-type, min-subunits,
// subunits, organisasjonsnummer, rolleinnehaver, role, exact-roles, json,
// env, format and columns.
//
// @Summary		Find test organizations
// @Description	Same as testudo find organizations: organizations in Enhetsregisteret in Tenor that exist in Register in the environment, with the leader or the person with the roles in role, or with rolleinnehaver the enhet the role is registered in.
// @Id				FindOrganizations
// @Tags			Find
// @Param			count				query	int			false	"Number of organizations to find."	minimum(1)	maximum(1000)	default(10)
// @Param			unit-type			query	[]string	false	"Unit types (default: AS, or with role every unit type that has the roles). Comma-separated, repeated, or both."	Enums(ADOS, ANNA, ANS, AS, ASA, BA, BBL, BO, BRL, DA, ENK, ESEK, FKF, FLI, FYLK, GFS, IKJP, IKS, IS, KBO, KF, KIRK, KOMM, KS, KTRF, NOKUS, NUF, OPMV, ORGL, PERS, PK, PRE, REV, SA, SAM, SE, SF, SPA, STAT, STI, SÆR, TVAM, UTLA, UTLANS, VIFE, VPFO)
// @Param			min-subunits		query	int			false	"Only organizations, or hovedenheter with subunits, with at least this many underenheter."	minimum(0)	default(0)
// @Param			subunits	query	bool		false	"Find underenheter (BEDR and AAFY) of organizations with the unit types in unit-type. Without a value, as in ?subunits, it is true."	default(false)
// @Param			organisasjonsnummer	query	[]string	false	"Organization numbers to find. Comma-separated, repeated, or both."
// @Param			rolleinnehaver		query	string		false	"Find organizations that hold this role in another enhet, with the enhet in externalRoles.from."	Enums(revisor, regnskapsforer, forretningsforer, revisoradressat, regnskapsforeradressat, konkursdebitor, personlige-konkurs, eierkommune, kirkelig-fellesraad, helseforetak, organisasjonsledd-offentlig-sektor, saerskilt-oppdelt-enhet, stifter)
// @Param			role				query	[]string	false	"Roles one person has in the organization (default: the leader), with the person in externalRoles.to. Comma-separated, repeated, or both."	Enums(daglig-leder, innehaver, styreleder, nestleder, styremedlem, varamedlem, observator, kontaktperson, norsk-representant, deltaker-delt-ansvar, deltaker-fullt-ansvar, komplementar, bestyrende-reder, forretningsforer, prokurist, prokurist-fellesskap, prokurist-hver-for-seg, signerer, signerer-fellesskap, signerer-hver-for-seg, bostyrer, kontorfelleskapmedlem, elektronisk-signeringsrettig, elektronisk-signeringsrett-tildeler, stifter)
// @Param			exact-roles	query	bool		false	"The person has exactly the roles in role, and no others in the organization. Without a value, as in ?exact-roles, it is true."	default(false)
// @Param			json	query	bool		false	"Answer with JSON, the same as format=json: each organization's document in Enhetsregisteret from Tenor, with the party in Register under party. Without a value, as in ?json, it is true."	default(false)
// @Param			env		query	string		false	"Environment: the section of the config file testudo serve reads, and the Register it asks (default: at23)."	Enums(tt02, at22, at23, yt01)
// @Param			format	query	string		false	"The format of the response: csv, json, or text as the command prints it (default: csv, or json with json)."	Enums(csv, json, text)
// @Param			columns				query	string		false	"Comma-separated columns with format=csv (default: organisasjonsnummer,navn,party.partyId,party.partyUuid). A column is the path to its value in the JSON, e.g. externalRoles.from.externalRoles.to.party.partyUuid. GET /options lists the columns. One of the externalRoles is picked with its role identifier or its index in brackets, e.g. externalRoles[daglig-leder].to.party.personIdentifier."
// @Produce		json
// @Success		200	{array}		parties.Organization	"The organizations, one per row in CSV."
// @Failure		400	{object}	errorBody	"A query parameter is unknown, or has a value it cannot have."
// @Failure		404	{object}	errorBody	"Nothing was found."
// @Failure		500	{object}	errorBody	"testudo serve failed."
// @Failure		502	{object}	errorBody	"Tenor or Register failed, or answered with what testudo serve did not expect."
// @Produce		json,text/csv,plain
// @Router			/find/organizations [get]
func (s *server) findOrganizations(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(s.log, "%s %s\n", r.Method, r.URL)
	query := r.URL.Query()

	if err := onlyParameters(query, "/find/organizations"); err != nil {
		writeError(w, err)
		return
	}

	count, err := intParameter(query, "count", 10)
	if err != nil {
		writeError(w, err)
		return
	}
	minSubunits, err := intParameter(query, "min-subunits", 0)
	if err != nil {
		writeError(w, err)
		return
	}
	subunits, err := boolParameter(query, "subunits")
	if err != nil {
		writeError(w, err)
		return
	}
	exactPersonRoles, err := boolParameter(query, "exact-roles")
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOutput, err := boolParameter(query, "json")
	if err != nil {
		writeError(w, err)
		return
	}

	// The API answers CSV unless told otherwise, where the command prints
	// text. json=true still gives JSON, as --json does.
	format := query.Get("format")
	if format == "" && !jsonOutput {
		format = output.FormatCSV
	}

	opts := &finder.OrganizationsOptions{
		Count:               count,
		UnitTypes:           listParameter(query, "unit-type"),
		Subunits:            subunits,
		MinSubunits:         minSubunits,
		OrganizationNumbers: listParameter(query, "organisasjonsnummer"),
		OrganizationRole:    query.Get("rolleinnehaver"),
		PersonRoles:         listParameter(query, "role"),
		ExactPersonRoles:    exactPersonRoles,
		JSONOutput:          jsonOutput,
		Env:                 cmp.Or(query.Get("env"), config.DefaultEnv),
		Output: output.Options{
			Format:  format,
			Columns: query.Get("columns"),
		},
	}

	if err := opts.Validate(query.Has("count")); err != nil {
		writeError(w, err)
		return
	}
	if err := opts.Output.Validate(opts.JSONOutput, finder.OrganizationColumns, finder.DefaultOrganizationColumns); err != nil {
		writeError(w, err)
		return
	}
	reg, err := s.registerClient(opts.Env)
	if err != nil {
		writeError(w, err)
		return
	}

	// The result is collected first, so an error halfway still gets an error
	// status rather than half a response.
	var out bytes.Buffer
	if err := finder.RunOrganizations(r.Context(), s.tenor, reg, &out, s.log, opts); err != nil {
		writeError(w, err)
		return
	}
	writeResult(w, opts.Output.EffectiveFormat(opts.JSONOutput), out.Bytes())
}

// findRoles is GET /find/roles. The query parameters are the flags of testudo
// find roles: organisasjonsnummer, json, env, format and columns.
//
// @Summary		Find the roles in organizations
// @Description	Same as testudo find roles: the roles in Enhetsregisteret of the organizations, with the holder of each role in Register.
// @Id				FindRoles
// @Tags			Find
// @Param			organisasjonsnummer	query	[]string	false	"Organization numbers whose roles are found. Comma-separated, repeated, or both."
// @Param			json	query	bool		false	"Answer with JSON, the same as format=json: each organization's document in Enhetsregisteret, with the holder of each role in its person or virksomhet. Without a value, as in ?json, it is true."	default(false)
// @Param			env		query	string		false	"Environment: the section of the config file testudo serve reads, and the Register it asks (default: at23)."	Enums(tt02, at22, at23, yt01)
// @Param			format	query	string		false	"The format of the response: csv, json, or text as the command prints it (default: csv, or json with json)."	Enums(csv, json, text)
// @Param			columns				query	string		false	"Comma-separated columns with format=csv (default: organisasjonsnummer,rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId). A column is the path to its value in the JSON, e.g. rollegrupper.roller.virksomhet.party.partyUuid. GET /options lists the columns."
// @Produce		json
// @Success		200	{array}		parties.Organization	"The organizations with their roles; in CSV one row per role, whose columns are paths in an organization with only that role."
// @Failure		400	{object}	errorBody	"A query parameter is unknown, or has a value it cannot have."
// @Failure		404	{object}	errorBody	"Nothing was found."
// @Failure		500	{object}	errorBody	"testudo serve failed."
// @Failure		502	{object}	errorBody	"Tenor or Register failed, or answered with what testudo serve did not expect."
// @Produce		json,text/csv,plain
// @Router			/find/roles [get]
func (s *server) findRoles(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(s.log, "%s %s\n", r.Method, r.URL)
	query := r.URL.Query()

	if err := onlyParameters(query, "/find/roles"); err != nil {
		writeError(w, err)
		return
	}

	jsonOutput, err := boolParameter(query, "json")
	if err != nil {
		writeError(w, err)
		return
	}

	// The API answers CSV unless told otherwise, where the command prints
	// text. json=true still gives JSON, as --json does.
	format := query.Get("format")
	if format == "" && !jsonOutput {
		format = output.FormatCSV
	}

	opts := &finder.RolesOptions{
		OrganizationNumbers: listParameter(query, "organisasjonsnummer"),
		JSONOutput:          jsonOutput,
		Env:                 cmp.Or(query.Get("env"), config.DefaultEnv),
		Output: output.Options{
			Format:  format,
			Columns: query.Get("columns"),
		},
	}

	if err := opts.Validate(); err != nil {
		writeError(w, err)
		return
	}
	if err := opts.Output.Validate(opts.JSONOutput, finder.RoleColumns, finder.DefaultRoleColumns); err != nil {
		writeError(w, err)
		return
	}
	reg, err := s.registerClient(opts.Env)
	if err != nil {
		writeError(w, err)
		return
	}

	// The result is collected first, so an error halfway still gets an error
	// status rather than half a response.
	var out bytes.Buffer
	if err := finder.RunRoles(r.Context(), s.tenor, reg, &out, s.log, opts); err != nil {
		writeError(w, err)
		return
	}
	writeResult(w, opts.Output.EffectiveFormat(opts.JSONOutput), out.Bytes())
}

// onlyParameters fails when the query has a parameter that the endpoint at
// path does not have in the OpenAPI document, so a misspelled flag is not
// silently ignored.
func onlyParameters(query url.Values, path string) error {
	allowed := queryParameters(path)
	for name := range query {
		if !slices.Contains(allowed, name) {
			slices.Sort(allowed)
			return fmt.Errorf("%w: unknown query parameter %q, use one of %s", errs.Invalid, name, strings.Join(allowed, ", "))
		}
	}
	return nil
}

// intParameter reads a number, or gives def when the parameter is missing.
func intParameter(query url.Values, name string, def int) (int, error) {
	if !query.Has(name) {
		return def, nil
	}
	n, err := strconv.Atoi(query.Get(name))
	if err != nil {
		return 0, fmt.Errorf("%w: %s must be a number, got %q", errs.Invalid, name, query.Get(name))
	}
	return n, nil
}

// boolParameter reads true or false. A parameter without a value is true, as
// a flag without a value is.
func boolParameter(query url.Values, name string) (bool, error) {
	if !query.Has(name) {
		return false, nil
	}
	if query.Get(name) == "" {
		return true, nil
	}
	b, err := strconv.ParseBool(query.Get(name))
	if err != nil {
		return false, fmt.Errorf("%w: %s must be true or false, got %q", errs.Invalid, name, query.Get(name))
	}
	return b, nil
}

// listParameter reads a list that is comma-separated, repeated or both, e.g.
// unit-type=AS,ENK or unit-type=AS&unit-type=ENK.
func listParameter(query url.Values, name string) []string {
	var list []string
	for _, value := range query[name] {
		for item := range strings.SplitSeq(value, ",") {
			if item = strings.TrimSpace(item); item != "" {
				list = append(list, item)
			}
		}
	}
	return list
}

// writeResult writes body with the content type of format.
func writeResult(w http.ResponseWriter, format string, body []byte) {
	switch format {
	case output.FormatJSON:
		w.Header().Set("Content-Type", "application/json")
	case output.FormatCSV:
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}
	w.Write(body)
}

// writeError writes err as {"error": "..."}, with a status that says whose
// fault it is.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, errs.Invalid):
		status = http.StatusBadRequest
	case errors.Is(err, errs.NotFound):
		status = http.StatusNotFound
	case errors.Is(err, errs.Connection), errors.Is(err, errs.InvalidResponse):
		status = http.StatusBadGateway
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorBody{Error: err.Error()})
}
