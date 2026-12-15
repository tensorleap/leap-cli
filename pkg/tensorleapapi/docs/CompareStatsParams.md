# CompareStatsParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProjectId** | **string** |  | 
**ReferenceVersionId** | **string** |  | 
**CandidateVersionId** | **string** |  | 
**Fields** | **[]string** | Numeric per-sample fields to compare, e.g. &#x60;metrics.kpi_accuracy&#x60;. | 
**Populations** | [**[]ComparePopulation**](ComparePopulation.md) | Sample populations (failure modes) to compare inside, by their filters. | 
**Filters** | Pointer to [**[]ESFilter**](ESFilter.md) | The dashboard&#39;s filters, applied to everything compared. | [optional] 

## Methods

### NewCompareStatsParams

`func NewCompareStatsParams(projectId string, referenceVersionId string, candidateVersionId string, fields []string, populations []ComparePopulation, ) *CompareStatsParams`

NewCompareStatsParams instantiates a new CompareStatsParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompareStatsParamsWithDefaults

`func NewCompareStatsParamsWithDefaults() *CompareStatsParams`

NewCompareStatsParamsWithDefaults instantiates a new CompareStatsParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProjectId

`func (o *CompareStatsParams) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *CompareStatsParams) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *CompareStatsParams) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.


### GetReferenceVersionId

`func (o *CompareStatsParams) GetReferenceVersionId() string`

GetReferenceVersionId returns the ReferenceVersionId field if non-nil, zero value otherwise.

### GetReferenceVersionIdOk

`func (o *CompareStatsParams) GetReferenceVersionIdOk() (*string, bool)`

GetReferenceVersionIdOk returns a tuple with the ReferenceVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceVersionId

`func (o *CompareStatsParams) SetReferenceVersionId(v string)`

SetReferenceVersionId sets ReferenceVersionId field to given value.


### GetCandidateVersionId

`func (o *CompareStatsParams) GetCandidateVersionId() string`

GetCandidateVersionId returns the CandidateVersionId field if non-nil, zero value otherwise.

### GetCandidateVersionIdOk

`func (o *CompareStatsParams) GetCandidateVersionIdOk() (*string, bool)`

GetCandidateVersionIdOk returns a tuple with the CandidateVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidateVersionId

`func (o *CompareStatsParams) SetCandidateVersionId(v string)`

SetCandidateVersionId sets CandidateVersionId field to given value.


### GetFields

`func (o *CompareStatsParams) GetFields() []string`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *CompareStatsParams) GetFieldsOk() (*[]string, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *CompareStatsParams) SetFields(v []string)`

SetFields sets Fields field to given value.


### GetPopulations

`func (o *CompareStatsParams) GetPopulations() []ComparePopulation`

GetPopulations returns the Populations field if non-nil, zero value otherwise.

### GetPopulationsOk

`func (o *CompareStatsParams) GetPopulationsOk() (*[]ComparePopulation, bool)`

GetPopulationsOk returns a tuple with the Populations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPopulations

`func (o *CompareStatsParams) SetPopulations(v []ComparePopulation)`

SetPopulations sets Populations field to given value.


### GetFilters

`func (o *CompareStatsParams) GetFilters() []ESFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *CompareStatsParams) GetFiltersOk() (*[]ESFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *CompareStatsParams) SetFilters(v []ESFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *CompareStatsParams) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


