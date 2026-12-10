# GenerateInsightsParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProjectId** | **string** |  | 
**VersionId** | Pointer to **string** |  | [optional] 
**Filters** | Pointer to [**[]ESFilter**](ESFilter.md) |  | [optional] 
**Refresh** | Pointer to **bool** |  | [optional] 
**ElementInstance** | Pointer to **bool** |  | [optional] 
**RunName** | Pointer to **string** |  | [optional] 
**Mode** | Pointer to [**InsightsGenerationMode**](InsightsGenerationMode.md) |  | [optional] 

## Methods

### NewGenerateInsightsParams

`func NewGenerateInsightsParams(projectId string, ) *GenerateInsightsParams`

NewGenerateInsightsParams instantiates a new GenerateInsightsParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGenerateInsightsParamsWithDefaults

`func NewGenerateInsightsParamsWithDefaults() *GenerateInsightsParams`

NewGenerateInsightsParamsWithDefaults instantiates a new GenerateInsightsParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProjectId

`func (o *GenerateInsightsParams) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *GenerateInsightsParams) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *GenerateInsightsParams) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.


### GetVersionId

`func (o *GenerateInsightsParams) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *GenerateInsightsParams) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *GenerateInsightsParams) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.

### HasVersionId

`func (o *GenerateInsightsParams) HasVersionId() bool`

HasVersionId returns a boolean if a field has been set.

### GetFilters

`func (o *GenerateInsightsParams) GetFilters() []ESFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *GenerateInsightsParams) GetFiltersOk() (*[]ESFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *GenerateInsightsParams) SetFilters(v []ESFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *GenerateInsightsParams) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetRefresh

`func (o *GenerateInsightsParams) GetRefresh() bool`

GetRefresh returns the Refresh field if non-nil, zero value otherwise.

### GetRefreshOk

`func (o *GenerateInsightsParams) GetRefreshOk() (*bool, bool)`

GetRefreshOk returns a tuple with the Refresh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefresh

`func (o *GenerateInsightsParams) SetRefresh(v bool)`

SetRefresh sets Refresh field to given value.

### HasRefresh

`func (o *GenerateInsightsParams) HasRefresh() bool`

HasRefresh returns a boolean if a field has been set.

### GetElementInstance

`func (o *GenerateInsightsParams) GetElementInstance() bool`

GetElementInstance returns the ElementInstance field if non-nil, zero value otherwise.

### GetElementInstanceOk

`func (o *GenerateInsightsParams) GetElementInstanceOk() (*bool, bool)`

GetElementInstanceOk returns a tuple with the ElementInstance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElementInstance

`func (o *GenerateInsightsParams) SetElementInstance(v bool)`

SetElementInstance sets ElementInstance field to given value.

### HasElementInstance

`func (o *GenerateInsightsParams) HasElementInstance() bool`

HasElementInstance returns a boolean if a field has been set.

### GetRunName

`func (o *GenerateInsightsParams) GetRunName() string`

GetRunName returns the RunName field if non-nil, zero value otherwise.

### GetRunNameOk

`func (o *GenerateInsightsParams) GetRunNameOk() (*string, bool)`

GetRunNameOk returns a tuple with the RunName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunName

`func (o *GenerateInsightsParams) SetRunName(v string)`

SetRunName sets RunName field to given value.

### HasRunName

`func (o *GenerateInsightsParams) HasRunName() bool`

HasRunName returns a boolean if a field has been set.

### GetMode

`func (o *GenerateInsightsParams) GetMode() InsightsGenerationMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *GenerateInsightsParams) GetModeOk() (*InsightsGenerationMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *GenerateInsightsParams) SetMode(v InsightsGenerationMode)`

SetMode sets Mode field to given value.

### HasMode

`func (o *GenerateInsightsParams) HasMode() bool`

HasMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


