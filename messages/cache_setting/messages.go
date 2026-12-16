package cachesetting

// Used by the v3 and v4 command trees; the v6 tree uses most of them too.
var (
	// [ general ]
	Usage                        = "cache-setting"
	CreateFlagHelp               = "Displays more information about the create cache-setting command"
	ListAskInputApplicationID    = "Enter the ID of the Application the Cache Setting is linked to:"
	CreateAskInputApplicationID  = "Enter the ID of the Application the Cache Setting will be linked to:"
	UpdateAskInputCacheSettingID = "Enter the ID of the Cache Setting you wish to update:"
	DeleteAskInputCacheID        = "Enter the ID of the Cache Setting you wish to delete:"
	DescribeAskInputCacheID      = "Enter the ID of the Cache Setting you wish to describe:"
	DescibeAskInputApplicationID = "Enter the ID of the Application the Cache Settings is linked to:"
	// [ list ]
	ListShortDescription = "Displays your Cache Settings configurations"
	ListLongDescription  = "Displays your Cache Settings configurations to be used with an Application"
	ListHelpFlag         = "Displays more information about the list cache-setting command"
	// [ create ]
	CreateShortDescription = "Creates a new Cache Settings configuration"
	CreateLongDescription  = "Creates a Cache Settings configuration based on given attributes to be used in Applications"
	CreateOutputSuccess    = "Created Cache Settings configuration with ID %d"
	CreateAskInputName     = "Enter the new Cache Setting's name:"
	UpdateShortDescription = "Updates a Cache Settings configuration"
	UpdateLongDescription  = "Updates a Cache Settings configuration based on given attributes to be used in Applications"
	UpdateOutputSuccess    = "Updated a Cache Settings configuration with ID %d"
	UpdateFlagHelp         = "Displays more information about the update cache-setting command"
	// [ describe ]
	DescribeShortDescription    = "Returns information about a specific Cache Settings configuration"
	DescribeLongDescription     = "Returns information about a specific Cache Settings configuration, based on a given ID, in details"
	DescribeFlagApplicationID   = "Unique identifier for an Application. The '--application-id' flag is required"
	DescribeFlagCacheSettingsID = "Unique identifier for a Cache Settings configuration. The '--cache-settings-id' flag is required"
	DescribeHelpFlag            = "Displays more information about the describe cache-setting command"
	// [ delete ]
	DeleteShortDescription    = "Deletes a Cache Settings configuration"
	DeleteLongDescription     = "Deletes a Cache Settings configuration from the Applications library based on its given ID"
	DeleteOutputSuccess       = "Caches settings configuration %d was successfully deleted"
	DeleteFlagApplicationID   = "Unique identifier for an Application"
	DeleteFlagCacheSettingsID = "The Cache Settings configuration key unique identifier"
	DeleteHelpFlag            = "Displays more information about the delete cache-setting command"
	// [ flags ]
	FlagApplicationID            = "Unique identifier for an Application"
	FlagCacheSettingID           = "Unique identifier for an Cache Setting"
	FlagName                     = "The Cache Settings configuration name"
	FlagFile                     = "Path to a JSON file containing the attributes of the Cache Settings configuration that will be created; you can use - for reading from stdin"
	FlagQueryStringFields        = "Gives a list of query strings parameters to be considered in the Cache Settings configuration, that will segregate the cache to the same URL"
	FlagCookieNames              = "Distinguishes objects in the Azion cache by name/value of cookies"
	FlagCacheByCookiesEnabled    = "Whether cache by cookies is active or not"
	FlagCacheByQueryString       = "Defines how you want the content to be cached according to variations of Query String in your URLs"
	FlagCachingForOptionsEnabled = "Whether caching for options is active or not"
	FlagCachingStringSortEnabled = "Whether caching string sort is active or not"
	FlagCachingForPostEnabled    = "Whether caching for post is active or not"
)

// Used by the v4 and v6 command trees.
var (
	FlagBrowserCacheMaxAge   = "Defines how long content is cached by the web browser before it expires"
	FlagTieredCachingEnabled = "Whether tiered caching is active or not"
)

// Used only by the v4 command tree.
var (
	FlagBrowserCacheSettingsFormerName = "Deprecated: use --browser-cache-behavior instead"
	FlagBrowserCacheBehavior           = "Configures how the browser handles cached content: 'honor' or 'override'"
)

// Used only by the v6 command tree.
var (
	FlagBrowserCacheBehaviorV6 = "Configures how the browser handles cached content: 'honor', 'override' or 'no-cache'"
	FlagCacheByQueryStringV6   = "How Query String variations segregate the cache: 'ignore', 'all', 'allowlist' or 'denylist'"
	FlagCacheByCookiesV6       = "How cookies segregate the cache: 'ignore', 'all', 'allowlist' or 'denylist'"
	FlagUpdateFile             = "Path to a JSON file containing the attributes of the Cache Settings configuration to change; you can use - for reading from stdin"
)

// Used only by the v3 command tree (bug-fix-only; see doc/plan.md).
var (
	FlagSliceConfigurationEnabled  = "Whether slice configuration is active or not"
	FlagSliceConfigurationRange    = "Informs slice configuration range"
	FlagAdaptiveDeliveryAction     = "Informs the Cache Settings configuration adaptive delivery action."
	FlagBrowserCacheSettings       = "Configures the amount of time that the content is cached in the web browser"
	FlagCdnCacheSettingsEnabled    = "Configures the amount of time Azion's Applications take to cache the content. It can either 'honor' Origin Cache Headers or 'override' Cache Settings"
	FlagSliceL2CachingEnabled      = "Whether slice L2 caching is active or not"
	FlagL2CachingEnabled           = "Whether L2 caching is active or not"
	FlagCdnCacheSettingsMaxTtl     = "Informs Application Cache Settings configuration maximum TTL"
	FlagBrowserCacheSettingsMaxTtl = "Informs Browser Cache Settings configuration maximum TTL"
)
