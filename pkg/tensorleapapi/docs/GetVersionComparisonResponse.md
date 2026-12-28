# GetVersionComparisonResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**State** | [**VersionComparisonState**](VersionComparisonState.md) |  | 
**Reason** | Pointer to **string** |  | [optional] 
**CurrentVersion** | Pointer to [**CurrentVersion**](CurrentVersion.md) |  | [optional] 
**Newest** | Pointer to [**CurrentVersion**](CurrentVersion.md) |  | [optional] 
**NewerReport** | Pointer to [**CurrentVersion**](CurrentVersion.md) |  | [optional] 
**Start** | Pointer to [**GroupStart**](GroupStart.md) |  | [optional] 
**Group** | Pointer to [**GroupView**](GroupView.md) |  | [optional] 
**Marks** | Pointer to [**[]ProgressMark**](ProgressMark.md) |  | [optional] 
**MarksNote** | Pointer to **string** |  | [optional] 

## Methods

### NewGetVersionComparisonResponse

`func NewGetVersionComparisonResponse(state VersionComparisonState, ) *GetVersionComparisonResponse`

NewGetVersionComparisonResponse instantiates a new GetVersionComparisonResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetVersionComparisonResponseWithDefaults

`func NewGetVersionComparisonResponseWithDefaults() *GetVersionComparisonResponse`

NewGetVersionComparisonResponseWithDefaults instantiates a new GetVersionComparisonResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetState

`func (o *GetVersionComparisonResponse) GetState() VersionComparisonState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *GetVersionComparisonResponse) GetStateOk() (*VersionComparisonState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *GetVersionComparisonResponse) SetState(v VersionComparisonState)`

SetState sets State field to given value.


### GetReason

`func (o *GetVersionComparisonResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *GetVersionComparisonResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *GetVersionComparisonResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *GetVersionComparisonResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetCurrentVersion

`func (o *GetVersionComparisonResponse) GetCurrentVersion() CurrentVersion`

GetCurrentVersion returns the CurrentVersion field if non-nil, zero value otherwise.

### GetCurrentVersionOk

`func (o *GetVersionComparisonResponse) GetCurrentVersionOk() (*CurrentVersion, bool)`

GetCurrentVersionOk returns a tuple with the CurrentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentVersion

`func (o *GetVersionComparisonResponse) SetCurrentVersion(v CurrentVersion)`

SetCurrentVersion sets CurrentVersion field to given value.

### HasCurrentVersion

`func (o *GetVersionComparisonResponse) HasCurrentVersion() bool`

HasCurrentVersion returns a boolean if a field has been set.

### GetNewest

`func (o *GetVersionComparisonResponse) GetNewest() CurrentVersion`

GetNewest returns the Newest field if non-nil, zero value otherwise.

### GetNewestOk

`func (o *GetVersionComparisonResponse) GetNewestOk() (*CurrentVersion, bool)`

GetNewestOk returns a tuple with the Newest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewest

`func (o *GetVersionComparisonResponse) SetNewest(v CurrentVersion)`

SetNewest sets Newest field to given value.

### HasNewest

`func (o *GetVersionComparisonResponse) HasNewest() bool`

HasNewest returns a boolean if a field has been set.

### GetNewerReport

`func (o *GetVersionComparisonResponse) GetNewerReport() CurrentVersion`

GetNewerReport returns the NewerReport field if non-nil, zero value otherwise.

### GetNewerReportOk

`func (o *GetVersionComparisonResponse) GetNewerReportOk() (*CurrentVersion, bool)`

GetNewerReportOk returns a tuple with the NewerReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewerReport

`func (o *GetVersionComparisonResponse) SetNewerReport(v CurrentVersion)`

SetNewerReport sets NewerReport field to given value.

### HasNewerReport

`func (o *GetVersionComparisonResponse) HasNewerReport() bool`

HasNewerReport returns a boolean if a field has been set.

### GetStart

`func (o *GetVersionComparisonResponse) GetStart() GroupStart`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *GetVersionComparisonResponse) GetStartOk() (*GroupStart, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *GetVersionComparisonResponse) SetStart(v GroupStart)`

SetStart sets Start field to given value.

### HasStart

`func (o *GetVersionComparisonResponse) HasStart() bool`

HasStart returns a boolean if a field has been set.

### GetGroup

`func (o *GetVersionComparisonResponse) GetGroup() GroupView`

GetGroup returns the Group field if non-nil, zero value otherwise.

### GetGroupOk

`func (o *GetVersionComparisonResponse) GetGroupOk() (*GroupView, bool)`

GetGroupOk returns a tuple with the Group field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroup

`func (o *GetVersionComparisonResponse) SetGroup(v GroupView)`

SetGroup sets Group field to given value.

### HasGroup

`func (o *GetVersionComparisonResponse) HasGroup() bool`

HasGroup returns a boolean if a field has been set.

### GetMarks

`func (o *GetVersionComparisonResponse) GetMarks() []ProgressMark`

GetMarks returns the Marks field if non-nil, zero value otherwise.

### GetMarksOk

`func (o *GetVersionComparisonResponse) GetMarksOk() (*[]ProgressMark, bool)`

GetMarksOk returns a tuple with the Marks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarks

`func (o *GetVersionComparisonResponse) SetMarks(v []ProgressMark)`

SetMarks sets Marks field to given value.

### HasMarks

`func (o *GetVersionComparisonResponse) HasMarks() bool`

HasMarks returns a boolean if a field has been set.

### GetMarksNote

`func (o *GetVersionComparisonResponse) GetMarksNote() string`

GetMarksNote returns the MarksNote field if non-nil, zero value otherwise.

### GetMarksNoteOk

`func (o *GetVersionComparisonResponse) GetMarksNoteOk() (*string, bool)`

GetMarksNoteOk returns a tuple with the MarksNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarksNote

`func (o *GetVersionComparisonResponse) SetMarksNote(v string)`

SetMarksNote sets MarksNote field to given value.

### HasMarksNote

`func (o *GetVersionComparisonResponse) HasMarksNote() bool`

HasMarksNote returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


