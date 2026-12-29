# ProgressEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**State** | [**ProgressState**](ProgressState.md) |  | 
**Flagged** | **bool** |  | 
**Since** | **string** |  | 
**AsOf** | **string** |  | 
**FirstFlagged** | **string** |  | 
**FixedIn** | Pointer to **string** |  | [optional] 
**LastFlagged** | **string** |  | 
**Insights** | [**[]ProgressInsight**](ProgressInsight.md) |  | 
**Field** | Pointer to [**ComparisonField**](ComparisonField.md) |  | [optional] 
**Change** | Pointer to [**ComparisonChange**](ComparisonChange.md) |  | [optional] 
**GapClosed** | Pointer to **float64** |  | [optional] 
**GapMargin** | Pointer to **float64** |  | [optional] 
**Caveats** | [**[]ProgressCaveat**](ProgressCaveat.md) |  | 
**Slice** | Pointer to **string** |  | [optional] 
**Card** | Pointer to [**ProgressCard**](ProgressCard.md) |  | [optional] 
**Fix** | Pointer to [**ProgressText**](ProgressText.md) |  | [optional] 
**History** | Pointer to [**[]ProgressPoint**](ProgressPoint.md) |  | [optional] 
**Tests** | Pointer to **[]string** |  | [optional] 

## Methods

### NewProgressEntry

`func NewProgressEntry(id string, state ProgressState, flagged bool, since string, asOf string, firstFlagged string, lastFlagged string, insights []ProgressInsight, caveats []ProgressCaveat, ) *ProgressEntry`

NewProgressEntry instantiates a new ProgressEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressEntryWithDefaults

`func NewProgressEntryWithDefaults() *ProgressEntry`

NewProgressEntryWithDefaults instantiates a new ProgressEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ProgressEntry) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProgressEntry) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProgressEntry) SetId(v string)`

SetId sets Id field to given value.


### GetState

`func (o *ProgressEntry) GetState() ProgressState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ProgressEntry) GetStateOk() (*ProgressState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ProgressEntry) SetState(v ProgressState)`

SetState sets State field to given value.


### GetFlagged

`func (o *ProgressEntry) GetFlagged() bool`

GetFlagged returns the Flagged field if non-nil, zero value otherwise.

### GetFlaggedOk

`func (o *ProgressEntry) GetFlaggedOk() (*bool, bool)`

GetFlaggedOk returns a tuple with the Flagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagged

`func (o *ProgressEntry) SetFlagged(v bool)`

SetFlagged sets Flagged field to given value.


### GetSince

`func (o *ProgressEntry) GetSince() string`

GetSince returns the Since field if non-nil, zero value otherwise.

### GetSinceOk

`func (o *ProgressEntry) GetSinceOk() (*string, bool)`

GetSinceOk returns a tuple with the Since field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSince

`func (o *ProgressEntry) SetSince(v string)`

SetSince sets Since field to given value.


### GetAsOf

`func (o *ProgressEntry) GetAsOf() string`

GetAsOf returns the AsOf field if non-nil, zero value otherwise.

### GetAsOfOk

`func (o *ProgressEntry) GetAsOfOk() (*string, bool)`

GetAsOfOk returns a tuple with the AsOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsOf

`func (o *ProgressEntry) SetAsOf(v string)`

SetAsOf sets AsOf field to given value.


### GetFirstFlagged

`func (o *ProgressEntry) GetFirstFlagged() string`

GetFirstFlagged returns the FirstFlagged field if non-nil, zero value otherwise.

### GetFirstFlaggedOk

`func (o *ProgressEntry) GetFirstFlaggedOk() (*string, bool)`

GetFirstFlaggedOk returns a tuple with the FirstFlagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstFlagged

`func (o *ProgressEntry) SetFirstFlagged(v string)`

SetFirstFlagged sets FirstFlagged field to given value.


### GetFixedIn

`func (o *ProgressEntry) GetFixedIn() string`

GetFixedIn returns the FixedIn field if non-nil, zero value otherwise.

### GetFixedInOk

`func (o *ProgressEntry) GetFixedInOk() (*string, bool)`

GetFixedInOk returns a tuple with the FixedIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedIn

`func (o *ProgressEntry) SetFixedIn(v string)`

SetFixedIn sets FixedIn field to given value.

### HasFixedIn

`func (o *ProgressEntry) HasFixedIn() bool`

HasFixedIn returns a boolean if a field has been set.

### GetLastFlagged

`func (o *ProgressEntry) GetLastFlagged() string`

GetLastFlagged returns the LastFlagged field if non-nil, zero value otherwise.

### GetLastFlaggedOk

`func (o *ProgressEntry) GetLastFlaggedOk() (*string, bool)`

GetLastFlaggedOk returns a tuple with the LastFlagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastFlagged

`func (o *ProgressEntry) SetLastFlagged(v string)`

SetLastFlagged sets LastFlagged field to given value.


### GetInsights

`func (o *ProgressEntry) GetInsights() []ProgressInsight`

GetInsights returns the Insights field if non-nil, zero value otherwise.

### GetInsightsOk

`func (o *ProgressEntry) GetInsightsOk() (*[]ProgressInsight, bool)`

GetInsightsOk returns a tuple with the Insights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsights

`func (o *ProgressEntry) SetInsights(v []ProgressInsight)`

SetInsights sets Insights field to given value.


### GetField

`func (o *ProgressEntry) GetField() ComparisonField`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ProgressEntry) GetFieldOk() (*ComparisonField, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ProgressEntry) SetField(v ComparisonField)`

SetField sets Field field to given value.

### HasField

`func (o *ProgressEntry) HasField() bool`

HasField returns a boolean if a field has been set.

### GetChange

`func (o *ProgressEntry) GetChange() ComparisonChange`

GetChange returns the Change field if non-nil, zero value otherwise.

### GetChangeOk

`func (o *ProgressEntry) GetChangeOk() (*ComparisonChange, bool)`

GetChangeOk returns a tuple with the Change field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChange

`func (o *ProgressEntry) SetChange(v ComparisonChange)`

SetChange sets Change field to given value.

### HasChange

`func (o *ProgressEntry) HasChange() bool`

HasChange returns a boolean if a field has been set.

### GetGapClosed

`func (o *ProgressEntry) GetGapClosed() float64`

GetGapClosed returns the GapClosed field if non-nil, zero value otherwise.

### GetGapClosedOk

`func (o *ProgressEntry) GetGapClosedOk() (*float64, bool)`

GetGapClosedOk returns a tuple with the GapClosed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGapClosed

`func (o *ProgressEntry) SetGapClosed(v float64)`

SetGapClosed sets GapClosed field to given value.

### HasGapClosed

`func (o *ProgressEntry) HasGapClosed() bool`

HasGapClosed returns a boolean if a field has been set.

### GetGapMargin

`func (o *ProgressEntry) GetGapMargin() float64`

GetGapMargin returns the GapMargin field if non-nil, zero value otherwise.

### GetGapMarginOk

`func (o *ProgressEntry) GetGapMarginOk() (*float64, bool)`

GetGapMarginOk returns a tuple with the GapMargin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGapMargin

`func (o *ProgressEntry) SetGapMargin(v float64)`

SetGapMargin sets GapMargin field to given value.

### HasGapMargin

`func (o *ProgressEntry) HasGapMargin() bool`

HasGapMargin returns a boolean if a field has been set.

### GetCaveats

`func (o *ProgressEntry) GetCaveats() []ProgressCaveat`

GetCaveats returns the Caveats field if non-nil, zero value otherwise.

### GetCaveatsOk

`func (o *ProgressEntry) GetCaveatsOk() (*[]ProgressCaveat, bool)`

GetCaveatsOk returns a tuple with the Caveats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaveats

`func (o *ProgressEntry) SetCaveats(v []ProgressCaveat)`

SetCaveats sets Caveats field to given value.


### GetSlice

`func (o *ProgressEntry) GetSlice() string`

GetSlice returns the Slice field if non-nil, zero value otherwise.

### GetSliceOk

`func (o *ProgressEntry) GetSliceOk() (*string, bool)`

GetSliceOk returns a tuple with the Slice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlice

`func (o *ProgressEntry) SetSlice(v string)`

SetSlice sets Slice field to given value.

### HasSlice

`func (o *ProgressEntry) HasSlice() bool`

HasSlice returns a boolean if a field has been set.

### GetCard

`func (o *ProgressEntry) GetCard() ProgressCard`

GetCard returns the Card field if non-nil, zero value otherwise.

### GetCardOk

`func (o *ProgressEntry) GetCardOk() (*ProgressCard, bool)`

GetCardOk returns a tuple with the Card field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCard

`func (o *ProgressEntry) SetCard(v ProgressCard)`

SetCard sets Card field to given value.

### HasCard

`func (o *ProgressEntry) HasCard() bool`

HasCard returns a boolean if a field has been set.

### GetFix

`func (o *ProgressEntry) GetFix() ProgressText`

GetFix returns the Fix field if non-nil, zero value otherwise.

### GetFixOk

`func (o *ProgressEntry) GetFixOk() (*ProgressText, bool)`

GetFixOk returns a tuple with the Fix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFix

`func (o *ProgressEntry) SetFix(v ProgressText)`

SetFix sets Fix field to given value.

### HasFix

`func (o *ProgressEntry) HasFix() bool`

HasFix returns a boolean if a field has been set.

### GetHistory

`func (o *ProgressEntry) GetHistory() []ProgressPoint`

GetHistory returns the History field if non-nil, zero value otherwise.

### GetHistoryOk

`func (o *ProgressEntry) GetHistoryOk() (*[]ProgressPoint, bool)`

GetHistoryOk returns a tuple with the History field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistory

`func (o *ProgressEntry) SetHistory(v []ProgressPoint)`

SetHistory sets History field to given value.

### HasHistory

`func (o *ProgressEntry) HasHistory() bool`

HasHistory returns a boolean if a field has been set.

### GetTests

`func (o *ProgressEntry) GetTests() []string`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *ProgressEntry) GetTestsOk() (*[]string, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *ProgressEntry) SetTests(v []string)`

SetTests sets Tests field to given value.

### HasTests

`func (o *ProgressEntry) HasTests() bool`

HasTests returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


