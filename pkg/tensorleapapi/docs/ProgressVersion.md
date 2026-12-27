# ProgressVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VersionId** | **string** |  | 
**ModelId** | **string** |  | 
**Name** | **string** |  | 
**OwnerId** | **string** |  | 
**PushedAt** | **time.Time** |  | 
**ReportId** | Pointer to **string** |  | [optional] 
**Overall** | [**[]ProgressMetric**](ProgressMetric.md) |  | 
**SettingsDiffer** | Pointer to **bool** |  | [optional] 
**Note** | Pointer to [**ProgressText**](ProgressText.md) |  | [optional] 
**OrphanFixes** | Pointer to [**[]ProgressText**](ProgressText.md) |  | [optional] 

## Methods

### NewProgressVersion

`func NewProgressVersion(versionId string, modelId string, name string, ownerId string, pushedAt time.Time, overall []ProgressMetric, ) *ProgressVersion`

NewProgressVersion instantiates a new ProgressVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressVersionWithDefaults

`func NewProgressVersionWithDefaults() *ProgressVersion`

NewProgressVersionWithDefaults instantiates a new ProgressVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersionId

`func (o *ProgressVersion) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *ProgressVersion) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *ProgressVersion) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.


### GetModelId

`func (o *ProgressVersion) GetModelId() string`

GetModelId returns the ModelId field if non-nil, zero value otherwise.

### GetModelIdOk

`func (o *ProgressVersion) GetModelIdOk() (*string, bool)`

GetModelIdOk returns a tuple with the ModelId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelId

`func (o *ProgressVersion) SetModelId(v string)`

SetModelId sets ModelId field to given value.


### GetName

`func (o *ProgressVersion) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProgressVersion) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProgressVersion) SetName(v string)`

SetName sets Name field to given value.


### GetOwnerId

`func (o *ProgressVersion) GetOwnerId() string`

GetOwnerId returns the OwnerId field if non-nil, zero value otherwise.

### GetOwnerIdOk

`func (o *ProgressVersion) GetOwnerIdOk() (*string, bool)`

GetOwnerIdOk returns a tuple with the OwnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerId

`func (o *ProgressVersion) SetOwnerId(v string)`

SetOwnerId sets OwnerId field to given value.


### GetPushedAt

`func (o *ProgressVersion) GetPushedAt() time.Time`

GetPushedAt returns the PushedAt field if non-nil, zero value otherwise.

### GetPushedAtOk

`func (o *ProgressVersion) GetPushedAtOk() (*time.Time, bool)`

GetPushedAtOk returns a tuple with the PushedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPushedAt

`func (o *ProgressVersion) SetPushedAt(v time.Time)`

SetPushedAt sets PushedAt field to given value.


### GetReportId

`func (o *ProgressVersion) GetReportId() string`

GetReportId returns the ReportId field if non-nil, zero value otherwise.

### GetReportIdOk

`func (o *ProgressVersion) GetReportIdOk() (*string, bool)`

GetReportIdOk returns a tuple with the ReportId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportId

`func (o *ProgressVersion) SetReportId(v string)`

SetReportId sets ReportId field to given value.

### HasReportId

`func (o *ProgressVersion) HasReportId() bool`

HasReportId returns a boolean if a field has been set.

### GetOverall

`func (o *ProgressVersion) GetOverall() []ProgressMetric`

GetOverall returns the Overall field if non-nil, zero value otherwise.

### GetOverallOk

`func (o *ProgressVersion) GetOverallOk() (*[]ProgressMetric, bool)`

GetOverallOk returns a tuple with the Overall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverall

`func (o *ProgressVersion) SetOverall(v []ProgressMetric)`

SetOverall sets Overall field to given value.


### GetSettingsDiffer

`func (o *ProgressVersion) GetSettingsDiffer() bool`

GetSettingsDiffer returns the SettingsDiffer field if non-nil, zero value otherwise.

### GetSettingsDifferOk

`func (o *ProgressVersion) GetSettingsDifferOk() (*bool, bool)`

GetSettingsDifferOk returns a tuple with the SettingsDiffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettingsDiffer

`func (o *ProgressVersion) SetSettingsDiffer(v bool)`

SetSettingsDiffer sets SettingsDiffer field to given value.

### HasSettingsDiffer

`func (o *ProgressVersion) HasSettingsDiffer() bool`

HasSettingsDiffer returns a boolean if a field has been set.

### GetNote

`func (o *ProgressVersion) GetNote() ProgressText`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *ProgressVersion) GetNoteOk() (*ProgressText, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *ProgressVersion) SetNote(v ProgressText)`

SetNote sets Note field to given value.

### HasNote

`func (o *ProgressVersion) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetOrphanFixes

`func (o *ProgressVersion) GetOrphanFixes() []ProgressText`

GetOrphanFixes returns the OrphanFixes field if non-nil, zero value otherwise.

### GetOrphanFixesOk

`func (o *ProgressVersion) GetOrphanFixesOk() (*[]ProgressText, bool)`

GetOrphanFixesOk returns a tuple with the OrphanFixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrphanFixes

`func (o *ProgressVersion) SetOrphanFixes(v []ProgressText)`

SetOrphanFixes sets OrphanFixes field to given value.

### HasOrphanFixes

`func (o *ProgressVersion) HasOrphanFixes() bool`

HasOrphanFixes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


