package purge

// Used by the v3, v4 and v6 command trees. The V6 names are the texts that
// differ on v6, which purges the Cache layer only.
var (
	Usage             = "purge"
	ShortDescription  = "Removes cache object before time-out"
	LongDescription   = "Deletes an object from the Cache or Tiered Cache layers before time-out"
	LongDescriptionV6 = "Deletes an object from the Cache layer before time-out"
	FlagHelp          = "Displays more information about the purge command"
	FlagWildcard      = "Specifies the Wildcard URL or Cache Key for the objects you want to purge. Only one Wildcard expression can be used per request."
	FlagCacheKeys     = "Provides a list of URLs that must be purged from Azion Cache"
	FlagUrls          = "Provides a list of URLs that must be purged from Azion Cache"
	FlagLayer         = "Specifies the layer the purge will be executed. Possible values: 'cache' or 'tiered_cache'"
	FlagLayerV6       = "Specifies the layer the purge will be executed. Possible value: 'cache'"
	PurgeSuccessful   = "Purge carried out successfully"
	AskForInput       = "Enter the URLs you wish to purge, separated by commas"
	AskPurgeType      = "Choose a purge type:"
)
