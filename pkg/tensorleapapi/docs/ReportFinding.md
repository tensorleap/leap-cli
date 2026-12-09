# ReportFinding

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Severity** | Pointer to **float64** |  | [optional] 
**Title** | **string** |  | 
**ShortTitle** | Pointer to **string** |  | [optional] 
**SampleCount** | Pointer to **string** |  | [optional] 
**FirstAction** | Pointer to **string** |  | [optional] 
**Chips** | **[]string** |  | 
**BottomLine** | **string** |  | 
**RootCause** | Pointer to [**ReportRootCause**](ReportRootCause.md) |  | [optional] 
**Analysis** | **[]string** |  | 
**Split** | [**[]ReportSplitPart**](ReportSplitPart.md) |  | 
**Contrast** | [**[]ReportContrast**](ReportContrast.md) |  | 
**Observations** | Pointer to **string** |  | [optional] 
**Samples** | Pointer to [**ReportSamples**](ReportSamples.md) |  | [optional] 
**DoNext** | **[]string** |  | 
**Test** | Pointer to [**ReportTest**](ReportTest.md) |  | [optional] 

## Methods

### NewReportFinding

`func NewReportFinding(id string, title string, chips []string, bottomLine string, analysis []string, split []ReportSplitPart, contrast []ReportContrast, doNext []string, ) *ReportFinding`

NewReportFinding instantiates a new ReportFinding object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReportFindingWithDefaults

`func NewReportFindingWithDefaults() *ReportFinding`

NewReportFindingWithDefaults instantiates a new ReportFinding object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ReportFinding) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ReportFinding) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ReportFinding) SetId(v string)`

SetId sets Id field to given value.


### GetSeverity

`func (o *ReportFinding) GetSeverity() float64`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *ReportFinding) GetSeverityOk() (*float64, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *ReportFinding) SetSeverity(v float64)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *ReportFinding) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### GetTitle

`func (o *ReportFinding) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ReportFinding) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ReportFinding) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetShortTitle

`func (o *ReportFinding) GetShortTitle() string`

GetShortTitle returns the ShortTitle field if non-nil, zero value otherwise.

### GetShortTitleOk

`func (o *ReportFinding) GetShortTitleOk() (*string, bool)`

GetShortTitleOk returns a tuple with the ShortTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortTitle

`func (o *ReportFinding) SetShortTitle(v string)`

SetShortTitle sets ShortTitle field to given value.

### HasShortTitle

`func (o *ReportFinding) HasShortTitle() bool`

HasShortTitle returns a boolean if a field has been set.

### GetSampleCount

`func (o *ReportFinding) GetSampleCount() string`

GetSampleCount returns the SampleCount field if non-nil, zero value otherwise.

### GetSampleCountOk

`func (o *ReportFinding) GetSampleCountOk() (*string, bool)`

GetSampleCountOk returns a tuple with the SampleCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSampleCount

`func (o *ReportFinding) SetSampleCount(v string)`

SetSampleCount sets SampleCount field to given value.

### HasSampleCount

`func (o *ReportFinding) HasSampleCount() bool`

HasSampleCount returns a boolean if a field has been set.

### GetFirstAction

`func (o *ReportFinding) GetFirstAction() string`

GetFirstAction returns the FirstAction field if non-nil, zero value otherwise.

### GetFirstActionOk

`func (o *ReportFinding) GetFirstActionOk() (*string, bool)`

GetFirstActionOk returns a tuple with the FirstAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstAction

`func (o *ReportFinding) SetFirstAction(v string)`

SetFirstAction sets FirstAction field to given value.

### HasFirstAction

`func (o *ReportFinding) HasFirstAction() bool`

HasFirstAction returns a boolean if a field has been set.

### GetChips

`func (o *ReportFinding) GetChips() []string`

GetChips returns the Chips field if non-nil, zero value otherwise.

### GetChipsOk

`func (o *ReportFinding) GetChipsOk() (*[]string, bool)`

GetChipsOk returns a tuple with the Chips field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChips

`func (o *ReportFinding) SetChips(v []string)`

SetChips sets Chips field to given value.


### GetBottomLine

`func (o *ReportFinding) GetBottomLine() string`

GetBottomLine returns the BottomLine field if non-nil, zero value otherwise.

### GetBottomLineOk

`func (o *ReportFinding) GetBottomLineOk() (*string, bool)`

GetBottomLineOk returns a tuple with the BottomLine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBottomLine

`func (o *ReportFinding) SetBottomLine(v string)`

SetBottomLine sets BottomLine field to given value.


### GetRootCause

`func (o *ReportFinding) GetRootCause() ReportRootCause`

GetRootCause returns the RootCause field if non-nil, zero value otherwise.

### GetRootCauseOk

`func (o *ReportFinding) GetRootCauseOk() (*ReportRootCause, bool)`

GetRootCauseOk returns a tuple with the RootCause field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRootCause

`func (o *ReportFinding) SetRootCause(v ReportRootCause)`

SetRootCause sets RootCause field to given value.

### HasRootCause

`func (o *ReportFinding) HasRootCause() bool`

HasRootCause returns a boolean if a field has been set.

### GetAnalysis

`func (o *ReportFinding) GetAnalysis() []string`

GetAnalysis returns the Analysis field if non-nil, zero value otherwise.

### GetAnalysisOk

`func (o *ReportFinding) GetAnalysisOk() (*[]string, bool)`

GetAnalysisOk returns a tuple with the Analysis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnalysis

`func (o *ReportFinding) SetAnalysis(v []string)`

SetAnalysis sets Analysis field to given value.


### GetSplit

`func (o *ReportFinding) GetSplit() []ReportSplitPart`

GetSplit returns the Split field if non-nil, zero value otherwise.

### GetSplitOk

`func (o *ReportFinding) GetSplitOk() (*[]ReportSplitPart, bool)`

GetSplitOk returns a tuple with the Split field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSplit

`func (o *ReportFinding) SetSplit(v []ReportSplitPart)`

SetSplit sets Split field to given value.


### GetContrast

`func (o *ReportFinding) GetContrast() []ReportContrast`

GetContrast returns the Contrast field if non-nil, zero value otherwise.

### GetContrastOk

`func (o *ReportFinding) GetContrastOk() (*[]ReportContrast, bool)`

GetContrastOk returns a tuple with the Contrast field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContrast

`func (o *ReportFinding) SetContrast(v []ReportContrast)`

SetContrast sets Contrast field to given value.


### GetObservations

`func (o *ReportFinding) GetObservations() string`

GetObservations returns the Observations field if non-nil, zero value otherwise.

### GetObservationsOk

`func (o *ReportFinding) GetObservationsOk() (*string, bool)`

GetObservationsOk returns a tuple with the Observations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservations

`func (o *ReportFinding) SetObservations(v string)`

SetObservations sets Observations field to given value.

### HasObservations

`func (o *ReportFinding) HasObservations() bool`

HasObservations returns a boolean if a field has been set.

### GetSamples

`func (o *ReportFinding) GetSamples() ReportSamples`

GetSamples returns the Samples field if non-nil, zero value otherwise.

### GetSamplesOk

`func (o *ReportFinding) GetSamplesOk() (*ReportSamples, bool)`

GetSamplesOk returns a tuple with the Samples field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamples

`func (o *ReportFinding) SetSamples(v ReportSamples)`

SetSamples sets Samples field to given value.

### HasSamples

`func (o *ReportFinding) HasSamples() bool`

HasSamples returns a boolean if a field has been set.

### GetDoNext

`func (o *ReportFinding) GetDoNext() []string`

GetDoNext returns the DoNext field if non-nil, zero value otherwise.

### GetDoNextOk

`func (o *ReportFinding) GetDoNextOk() (*[]string, bool)`

GetDoNextOk returns a tuple with the DoNext field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDoNext

`func (o *ReportFinding) SetDoNext(v []string)`

SetDoNext sets DoNext field to given value.


### GetTest

`func (o *ReportFinding) GetTest() ReportTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *ReportFinding) GetTestOk() (*ReportTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *ReportFinding) SetTest(v ReportTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *ReportFinding) HasTest() bool`

HasTest returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


