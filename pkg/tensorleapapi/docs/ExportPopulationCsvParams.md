# ExportPopulationCsvParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LatentSpaceType** | Pointer to **string** | The latent space the scatter shows: only its samples are exported. Without one, every sample that the filters match. | [optional] 
**ElementInstance** | Pointer to **bool** |  | [optional] 
**Filters** | Pointer to [**[]ESFilter**](ESFilter.md) |  | [optional] 
**VersionId** | **string** |  | 
**ProjectId** | **string** |  | 
**Columns** | **[]string** |  | 

## Methods

### NewExportPopulationCsvParams

`func NewExportPopulationCsvParams(versionId string, projectId string, columns []string, ) *ExportPopulationCsvParams`

NewExportPopulationCsvParams instantiates a new ExportPopulationCsvParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExportPopulationCsvParamsWithDefaults

`func NewExportPopulationCsvParamsWithDefaults() *ExportPopulationCsvParams`

NewExportPopulationCsvParamsWithDefaults instantiates a new ExportPopulationCsvParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLatentSpaceType

`func (o *ExportPopulationCsvParams) GetLatentSpaceType() string`

GetLatentSpaceType returns the LatentSpaceType field if non-nil, zero value otherwise.

### GetLatentSpaceTypeOk

`func (o *ExportPopulationCsvParams) GetLatentSpaceTypeOk() (*string, bool)`

GetLatentSpaceTypeOk returns a tuple with the LatentSpaceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatentSpaceType

`func (o *ExportPopulationCsvParams) SetLatentSpaceType(v string)`

SetLatentSpaceType sets LatentSpaceType field to given value.

### HasLatentSpaceType

`func (o *ExportPopulationCsvParams) HasLatentSpaceType() bool`

HasLatentSpaceType returns a boolean if a field has been set.

### GetElementInstance

`func (o *ExportPopulationCsvParams) GetElementInstance() bool`

GetElementInstance returns the ElementInstance field if non-nil, zero value otherwise.

### GetElementInstanceOk

`func (o *ExportPopulationCsvParams) GetElementInstanceOk() (*bool, bool)`

GetElementInstanceOk returns a tuple with the ElementInstance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElementInstance

`func (o *ExportPopulationCsvParams) SetElementInstance(v bool)`

SetElementInstance sets ElementInstance field to given value.

### HasElementInstance

`func (o *ExportPopulationCsvParams) HasElementInstance() bool`

HasElementInstance returns a boolean if a field has been set.

### GetFilters

`func (o *ExportPopulationCsvParams) GetFilters() []ESFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ExportPopulationCsvParams) GetFiltersOk() (*[]ESFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ExportPopulationCsvParams) SetFilters(v []ESFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ExportPopulationCsvParams) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetVersionId

`func (o *ExportPopulationCsvParams) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *ExportPopulationCsvParams) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *ExportPopulationCsvParams) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.


### GetProjectId

`func (o *ExportPopulationCsvParams) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *ExportPopulationCsvParams) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *ExportPopulationCsvParams) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.


### GetColumns

`func (o *ExportPopulationCsvParams) GetColumns() []string`

GetColumns returns the Columns field if non-nil, zero value otherwise.

### GetColumnsOk

`func (o *ExportPopulationCsvParams) GetColumnsOk() (*[]string, bool)`

GetColumnsOk returns a tuple with the Columns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumns

`func (o *ExportPopulationCsvParams) SetColumns(v []string)`

SetColumns sets Columns field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


