# ReportContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SchemaVersion** | **float64** |  | 
**Project** | **string** |  | 
**Version** | **string** |  | 
**Evaluated** | Pointer to **string** |  | [optional] 
**Coverage** | Pointer to **string** |  | [optional] 
**Modality** | [**ReportModality**](ReportModality.md) |  | 
**Tiles** | [**[]ReportTile**](ReportTile.md) |  | 
**Summary** | **string** |  | 
**Groups** | [**[]ReportGroup**](ReportGroup.md) |  | 

## Methods

### NewReportContent

`func NewReportContent(schemaVersion float64, project string, version string, modality ReportModality, tiles []ReportTile, summary string, groups []ReportGroup, ) *ReportContent`

NewReportContent instantiates a new ReportContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReportContentWithDefaults

`func NewReportContentWithDefaults() *ReportContent`

NewReportContentWithDefaults instantiates a new ReportContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchemaVersion

`func (o *ReportContent) GetSchemaVersion() float64`

GetSchemaVersion returns the SchemaVersion field if non-nil, zero value otherwise.

### GetSchemaVersionOk

`func (o *ReportContent) GetSchemaVersionOk() (*float64, bool)`

GetSchemaVersionOk returns a tuple with the SchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaVersion

`func (o *ReportContent) SetSchemaVersion(v float64)`

SetSchemaVersion sets SchemaVersion field to given value.


### GetProject

`func (o *ReportContent) GetProject() string`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *ReportContent) GetProjectOk() (*string, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *ReportContent) SetProject(v string)`

SetProject sets Project field to given value.


### GetVersion

`func (o *ReportContent) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ReportContent) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ReportContent) SetVersion(v string)`

SetVersion sets Version field to given value.


### GetEvaluated

`func (o *ReportContent) GetEvaluated() string`

GetEvaluated returns the Evaluated field if non-nil, zero value otherwise.

### GetEvaluatedOk

`func (o *ReportContent) GetEvaluatedOk() (*string, bool)`

GetEvaluatedOk returns a tuple with the Evaluated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluated

`func (o *ReportContent) SetEvaluated(v string)`

SetEvaluated sets Evaluated field to given value.

### HasEvaluated

`func (o *ReportContent) HasEvaluated() bool`

HasEvaluated returns a boolean if a field has been set.

### GetCoverage

`func (o *ReportContent) GetCoverage() string`

GetCoverage returns the Coverage field if non-nil, zero value otherwise.

### GetCoverageOk

`func (o *ReportContent) GetCoverageOk() (*string, bool)`

GetCoverageOk returns a tuple with the Coverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverage

`func (o *ReportContent) SetCoverage(v string)`

SetCoverage sets Coverage field to given value.

### HasCoverage

`func (o *ReportContent) HasCoverage() bool`

HasCoverage returns a boolean if a field has been set.

### GetModality

`func (o *ReportContent) GetModality() ReportModality`

GetModality returns the Modality field if non-nil, zero value otherwise.

### GetModalityOk

`func (o *ReportContent) GetModalityOk() (*ReportModality, bool)`

GetModalityOk returns a tuple with the Modality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModality

`func (o *ReportContent) SetModality(v ReportModality)`

SetModality sets Modality field to given value.


### GetTiles

`func (o *ReportContent) GetTiles() []ReportTile`

GetTiles returns the Tiles field if non-nil, zero value otherwise.

### GetTilesOk

`func (o *ReportContent) GetTilesOk() (*[]ReportTile, bool)`

GetTilesOk returns a tuple with the Tiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTiles

`func (o *ReportContent) SetTiles(v []ReportTile)`

SetTiles sets Tiles field to given value.


### GetSummary

`func (o *ReportContent) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ReportContent) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ReportContent) SetSummary(v string)`

SetSummary sets Summary field to given value.


### GetGroups

`func (o *ReportContent) GetGroups() []ReportGroup`

GetGroups returns the Groups field if non-nil, zero value otherwise.

### GetGroupsOk

`func (o *ReportContent) GetGroupsOk() (*[]ReportGroup, bool)`

GetGroupsOk returns a tuple with the Groups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroups

`func (o *ReportContent) SetGroups(v []ReportGroup)`

SetGroups sets Groups field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


