# GetVersionComparisonParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProjectId** | **string** |  | 
**VersionId** | **string** |  | 
**ReportId** | Pointer to **string** |  | [optional] 
**Refresh** | Pointer to **bool** |  | [optional] 

## Methods

### NewGetVersionComparisonParams

`func NewGetVersionComparisonParams(projectId string, versionId string, ) *GetVersionComparisonParams`

NewGetVersionComparisonParams instantiates a new GetVersionComparisonParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetVersionComparisonParamsWithDefaults

`func NewGetVersionComparisonParamsWithDefaults() *GetVersionComparisonParams`

NewGetVersionComparisonParamsWithDefaults instantiates a new GetVersionComparisonParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProjectId

`func (o *GetVersionComparisonParams) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *GetVersionComparisonParams) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *GetVersionComparisonParams) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.


### GetVersionId

`func (o *GetVersionComparisonParams) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *GetVersionComparisonParams) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *GetVersionComparisonParams) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.


### GetReportId

`func (o *GetVersionComparisonParams) GetReportId() string`

GetReportId returns the ReportId field if non-nil, zero value otherwise.

### GetReportIdOk

`func (o *GetVersionComparisonParams) GetReportIdOk() (*string, bool)`

GetReportIdOk returns a tuple with the ReportId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportId

`func (o *GetVersionComparisonParams) SetReportId(v string)`

SetReportId sets ReportId field to given value.

### HasReportId

`func (o *GetVersionComparisonParams) HasReportId() bool`

HasReportId returns a boolean if a field has been set.

### GetRefresh

`func (o *GetVersionComparisonParams) GetRefresh() bool`

GetRefresh returns the Refresh field if non-nil, zero value otherwise.

### GetRefreshOk

`func (o *GetVersionComparisonParams) GetRefreshOk() (*bool, bool)`

GetRefreshOk returns a tuple with the Refresh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefresh

`func (o *GetVersionComparisonParams) SetRefresh(v bool)`

SetRefresh sets Refresh field to given value.

### HasRefresh

`func (o *GetVersionComparisonParams) HasRefresh() bool`

HasRefresh returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


