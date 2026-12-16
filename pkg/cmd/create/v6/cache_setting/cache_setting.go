package cachesetting

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/cache_setting"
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

// Fields are the v4 command's, plus --enable-caching-string-sort, which v4
// has only on update. The edge cache behavior, stale cache, large file cache,
// the tiered cache topology and cache by device group are settings only
// --file sets.
type Fields struct {
	ApplicationID           int64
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

// settingFlags are the flags that set the Cache Setting. --file carries the
// same settings, so it is refused together with any of them: taking one
// source and dropping the other would report a setting that was never sent.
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
		Short:         msg.CreateShortDescription,
		Long:          msg.CreateLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
        $ azion create cache-setting --application-id 1673635839 --name "phototypesetting"
        $ azion create cache-setting --application-id 1673635839 --name "one hour" --browser-cache-behavior override --browser-cache-max-age 3600
        $ azion create cache-setting --application-id 1673635839 --name "by lang" --cache-by-query-string allowlist --query-string-fields lang,page
        $ azion create cache-setting --application-id 1673635839 --file "create.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", fields.ApplicationID, askInput, msg.CreateAskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}

			request := sdk.CacheSettingRequest{}

			if cmd.Flags().Changed("file") {
				for _, flag := range settingFlags {
					if cmd.Flags().Changed(flag) {
						return fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), flag)
					}
				}

				err := utils.FlagFileUnmarshalJSON(fields.Path, &request)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}
			} else {
				err := createRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}
			}

			response, err := registry.ApplicationsV6(f).CreateAppCacheSetting(context.Background(), applicationID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreateCacheSettings.Error(), err)
			}

			creatOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.CreateOutputSuccess, response.GetId()),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&creatOut)
		},
	}

	addFlags(cmd.Flags(), fields)
	return cmd
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagApplicationID)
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
	flags.StringVar(&fields.Path, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.CreateFlagHelp)
}

// createRequestFromFlags sets only the settings whose flag was given, so the
// API's defaults apply to the rest.
func createRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.CacheSettingRequest) error {
	changed := cmd.Flags().Changed

	if !changed("name") {
		answer, err := askInput(msg.CreateAskInputName)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		fields.Name = answer
	}
	if utils.IsEmpty(fields.Name) {
		return msg.ErrorMandatoryName
	}
	request.SetName(fields.Name)

	if changed("browser-cache-behavior") || changed("browser-cache-max-age") {
		browser := sdk.BrowserCacheModuleRequest{}
		if changed("browser-cache-behavior") {
			browser.SetBehavior(fields.BrowserCacheBehavior)
		}
		if changed("browser-cache-max-age") {
			browser.SetMaxAge(fields.BrowserCacheMaxAge)
		}
		request.SetBrowserCache(browser)
	}

	modules := sdk.CacheSettingsModulesRequest{}
	modulesSet := false

	if changed("tiered-caching-enabled") {
		tiered, err := strconv.ParseBool(fields.TieredCachingEnabled)
		if err != nil {
			return fmt.Errorf("%w: %q", msg.ErrorTieredCachingFlag, fields.TieredCachingEnabled)
		}
		cache := sdk.CacheSettingsCacheModuleRequest{}
		cache.SetTieredCache(sdk.CacheSettingsTieredCacheModuleRequest{Enabled: &tiered})
		modules.SetCache(cache)
		modulesSet = true
	}

	accelerator := sdk.CacheSettingsApplicationAcceleratorModuleRequest{}
	acceleratorSet := false

	if changed("cache-by-query-string") || changed("query-string-fields") || changed("enable-caching-string-sort") {
		vary := sdk.CacheVaryByQuerystringModuleRequest{}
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
		vary := sdk.CacheVaryByCookiesModuleRequest{}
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
		// Non-nil, so that both flags set to false send an empty list.
		methods := []string{}
		if changed("enable-caching-for-post") {
			post, err := strconv.ParseBool(fields.EnableCachingForPost)
			if err != nil {
				return fmt.Errorf("%w: %q", msg.ErrorCachingForPostFlag, fields.EnableCachingForPost)
			}
			if post {
				methods = append(methods, "post")
			}
		}
		if changed("enable-caching-for-options") {
			options, err := strconv.ParseBool(fields.EnableCachingForOptions)
			if err != nil {
				return fmt.Errorf("%w: %q", msg.ErrorCachingForOptionsFlag, fields.EnableCachingForOptions)
			}
			if options {
				methods = append(methods, "options")
			}
		}
		accelerator.SetCacheVaryByMethod(methods)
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
