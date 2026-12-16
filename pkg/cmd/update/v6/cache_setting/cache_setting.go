package cachesetting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	apiApplications "github.com/aziontech/azion-cli/pkg/api/v6/applications"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

// Fields are the v4 command's, without the deprecated
// --browser-cache-settings and with --tiered-caching-enabled, which v4 has
// only on create. The edge cache behavior, stale cache, large file cache, the
// tiered cache topology and cache by device group are settings only --file
// sets.
type Fields struct {
	ApplicationID           int64
	CacheSettingID          int64
	Name                    string
	BrowserCacheBehavior    string
	BrowserCacheMaxAge      int32
	CacheByQueryString      string
	QueryStringFields       []string
	EnableQueryStringSort   string
	CacheByCookies          string
	CookieNames             []string
	EnableCachingForPost    string
	EnableCachingForOptions string
	TieredCachingEnabled    string
	Path                    string
}

// settingFlags are the flags that change the Cache Setting. Global flags such
// as --format are inherited into cmd.Flags() and must not let an empty PATCH
// through, so only these and --file count as a field to update.
//
// --file carries the same settings, so it is refused together with any of
// them: taking one source and dropping the other would report a setting that
// was never sent.
var settingFlags = []string{
	"name", "browser-cache-behavior", "browser-cache-max-age",
	"cache-by-query-string", "query-string-fields", "enable-caching-string-sort",
	"cache-by-cookies", "cookie-names",
	"enable-caching-for-post", "enable-caching-for-options", "tiered-caching-enabled",
}

// askInput prompts for a missing input; tests replace it.
var askInput = utils.AskInput

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.UpdateShortDescription,
		Long:          msg.UpdateLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
        $ azion update cache-setting --application-id 1673635839 --cache-setting-id 107313 --name "phototypesetting"
        $ azion update cache-setting --application-id 1673635839 --cache-setting-id 107313 --browser-cache-behavior override --browser-cache-max-age 3600
        $ azion update cache-setting --application-id 1673635839 --cache-setting-id 107313 --enable-caching-for-post true
        $ azion update cache-setting --application-id 1673635839 --cache-setting-id 107313 --tiered-caching-enabled true
        $ azion update cache-setting --application-id 1673635839 --cache-setting-id 107313 --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			fromFile := cmd.Flags().Changed("file")
			if !fromFile && !anyFlagChanged(cmd, settingFlags...) {
				return msg.ErrorNoFieldInformed
			}
			if fromFile {
				for _, flag := range settingFlags {
					if cmd.Flags().Changed(flag) {
						return fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), flag)
					}
				}
			}

			// The IDs are never in the file: the v6 request body has none.
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", fields.ApplicationID, askInput, msg.ListAskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			cacheSettingID, err := cmdutil.ResolveID(cmd, "cache-setting-id", fields.CacheSettingID, askInput, msg.UpdateAskInputCacheSettingID, msg.ErrorInvalidCacheSettingID)
			if err != nil {
				return err
			}

			ctx := context.Background()
			client := registry.ApplicationsV6(f)
			request := sdk.PatchedCacheSettingRequest{}

			if fromFile {
				err := requestFromFile(fields.Path, &request)
				if err != nil {
					return err
				}

				// A file with no setting must not send an empty PATCH.
				body, err := json.Marshal(request)
				if err != nil {
					return err
				}
				if string(body) == "{}" {
					return msg.ErrorNoFieldInformed
				}
			} else {
				err := updateRequestFromFlags(ctx, cmd, fields, client, applicationID, cacheSettingID, &request)
				if err != nil {
					return err
				}
			}

			response, err := client.PatchAppCacheSetting(ctx, applicationID, cacheSettingID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorUpdateCacheSettings.Error(), err)
			}

			updateOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.UpdateOutputSuccess, response.GetId()),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&updateOut)
		},
	}

	addFlags(cmd.Flags(), fields)
	return cmd
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	flags.Int64Var(&fields.CacheSettingID, "cache-setting-id", 0, msg.FlagCacheSettingID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.BrowserCacheBehavior, "browser-cache-behavior", "", msg.FlagBrowserCacheBehaviorV6)
	flags.Int32Var(&fields.BrowserCacheMaxAge, "browser-cache-max-age", 0, msg.FlagBrowserCacheMaxAge)
	flags.StringVar(&fields.CacheByQueryString, "cache-by-query-string", "", msg.FlagCacheByQueryStringV6)
	flags.StringSliceVar(&fields.QueryStringFields, "query-string-fields", []string{}, msg.FlagQueryStringFields)
	flags.StringVar(&fields.EnableQueryStringSort, "enable-caching-string-sort", "", msg.FlagCachingStringSortEnabled)
	flags.StringVar(&fields.CacheByCookies, "cache-by-cookies", "", msg.FlagCacheByCookiesV6)
	flags.StringSliceVar(&fields.CookieNames, "cookie-names", []string{}, msg.FlagCookieNames)
	flags.StringVar(&fields.EnableCachingForPost, "enable-caching-for-post", "", msg.FlagCachingForPostEnabled)
	flags.StringVar(&fields.EnableCachingForOptions, "enable-caching-for-options", "", msg.FlagCachingForOptionsEnabled)
	flags.StringVar(&fields.TieredCachingEnabled, "tiered-caching-enabled", "", msg.FlagTieredCachingEnabled)
	flags.StringVar(&fields.Path, "file", "", msg.FlagUpdateFile)
	flags.BoolP("help", "h", false, msg.UpdateFlagHelp)
}

// requestFromFile decodes the --file body. A field the PATCH body does not
// have is refused: the SDK would drop it and the update would be reported as
// done without it.
func requestFromFile(path string, request *sdk.PatchedCacheSettingRequest) error {
	data, err := utils.ReadFlagFile(path)
	if err != nil {
		logger.Debug("Error while reading <"+path+"> file", zap.Error(err))
		return utils.ErrorUnmarshalReader
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(request); err != nil {
		logger.Debug("Error while parsing <"+path+"> file", zap.Error(err))
		// encoding/json has no typed error for an unknown field; its message
		// is the only way to tell it from malformed JSON.
		if field, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			return fmt.Errorf(msg.ErrorUpdateFileUnknownField.Error(), field)
		}
		return utils.ErrorUnmarshalReader
	}

	// Decode stops at the end of the first JSON value. Anything after it is
	// refused, as json.Unmarshal would: sending the first value and dropping
	// the rest would apply an update the file did not describe.
	if _, err := dec.Token(); err != io.EOF {
		logger.Debug("Unexpected content after the JSON value in <" + path + "> file")
		return utils.ErrorUnmarshalReader
	}
	return nil
}

// updateRequestFromFlags sets only the settings whose flag was given.
func updateRequestFromFlags(ctx context.Context, cmd *cobra.Command, fields *Fields, client *apiApplications.Client, applicationID, cacheSettingID int64, request *sdk.PatchedCacheSettingRequest) error {
	changed := cmd.Flags().Changed

	if changed("name") {
		request.SetName(fields.Name)
	}

	if changed("browser-cache-behavior") || changed("browser-cache-max-age") {
		browser := sdk.PatchedBrowserCacheModuleRequest{}
		if changed("browser-cache-behavior") {
			browser.SetBehavior(fields.BrowserCacheBehavior)
		}
		if changed("browser-cache-max-age") {
			browser.SetMaxAge(fields.BrowserCacheMaxAge)
		}
		request.SetBrowserCache(browser)
	}

	modules := sdk.PatchedCacheSettingsModulesRequest{}
	modulesSet := false

	if changed("tiered-caching-enabled") {
		tiered, err := strconv.ParseBool(fields.TieredCachingEnabled)
		if err != nil {
			return fmt.Errorf("%w: %q", msg.ErrorTieredCachingFlag, fields.TieredCachingEnabled)
		}
		cache := sdk.PatchedCacheSettingsCacheModuleRequest{}
		cache.SetTieredCache(sdk.PatchedCacheSettingsTieredCacheModuleRequest{Enabled: &tiered})
		modules.SetCache(cache)
		modulesSet = true
	}

	accelerator := sdk.PatchedCacheSettingsApplicationAcceleratorModuleRequest{}
	acceleratorSet := false

	if changed("cache-by-query-string") || changed("query-string-fields") || changed("enable-caching-string-sort") {
		vary := sdk.PatchedCacheVaryByQuerystringModuleRequest{}
		if changed("cache-by-query-string") {
			vary.SetBehavior(fields.CacheByQueryString)
		}
		if changed("query-string-fields") {
			vary.SetFields(fields.QueryStringFields)
		}
		if changed("enable-caching-string-sort") {
			sort, err := strconv.ParseBool(fields.EnableQueryStringSort)
			if err != nil {
				return fmt.Errorf("%w: %q", msg.ErrorCachingStringSortFlag, fields.EnableQueryStringSort)
			}
			vary.SetSortEnabled(sort)
		}
		accelerator.SetCacheVaryByQuerystring(vary)
		acceleratorSet = true
	}

	if changed("cache-by-cookies") || changed("cookie-names") {
		vary := sdk.PatchedCacheVaryByCookiesModuleRequest{}
		if changed("cache-by-cookies") {
			vary.SetBehavior(fields.CacheByCookies)
		}
		if changed("cookie-names") {
			vary.SetCookieNames(fields.CookieNames)
		}
		accelerator.SetCacheVaryByCookies(vary)
		acceleratorSet = true
	}

	if changed("enable-caching-for-post") || changed("enable-caching-for-options") {
		toggles := map[string]bool{}
		if changed("enable-caching-for-post") {
			post, err := strconv.ParseBool(fields.EnableCachingForPost)
			if err != nil {
				return fmt.Errorf("%w: %q", msg.ErrorCachingForPostFlag, fields.EnableCachingForPost)
			}
			toggles["post"] = post
		}
		if changed("enable-caching-for-options") {
			options, err := strconv.ParseBool(fields.EnableCachingForOptions)
			if err != nil {
				return fmt.Errorf("%w: %q", msg.ErrorCachingForOptionsFlag, fields.EnableCachingForOptions)
			}
			toggles["options"] = options
		}

		// The API holds the cached methods as one list and a PATCH replaces
		// it whole. Each flag turns a single method on or off, so the list
		// sent starts from the one the API has: otherwise enabling POST
		// would silently disable OPTIONS.
		current, err := client.GetAppCacheSetting(ctx, applicationID, cacheSettingID)
		if err != nil {
			return fmt.Errorf(msg.ErrorGetCache.Error(), err)
		}
		currentModules := current.GetModules()
		currentAccelerator := currentModules.GetApplicationAccelerator()
		accelerator.SetCacheVaryByMethod(toggleMethods(currentAccelerator.GetCacheVaryByMethod(), toggles))
		acceleratorSet = true
	}

	if acceleratorSet {
		modules.SetApplicationAccelerator(accelerator)
		modulesSet = true
	}
	if modulesSet {
		request.SetModules(modules)
	}

	return nil
}

// toggleMethods returns methods with each method in toggles added (true) or
// removed (false) and the others untouched, in a stable order. The result is
// never nil, so that an emptied list is sent as [] and not left out.
func toggleMethods(methods []string, toggles map[string]bool) []string {
	out := make([]string, 0, len(methods)+len(toggles))
	for _, m := range methods {
		if _, toggled := toggles[m]; !toggled {
			out = append(out, m)
		}
	}
	for _, m := range []string{"post", "options"} {
		if toggles[m] {
			out = append(out, m)
		}
	}
	return out
}

func anyFlagChanged(cmd *cobra.Command, names ...string) bool {
	for _, name := range names {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}
