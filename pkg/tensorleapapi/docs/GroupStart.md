# GroupStart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**By** | **string** |  | 
**At** | **time.Time** |  | 
**Left** | Pointer to **string** |  | [optional] 
**LeftReportId** | Pointer to **string** |  | [optional] 

## Methods

### NewGroupStart

`func NewGroupStart(by string, at time.Time, ) *GroupStart`

NewGroupStart instantiates a new GroupStart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupStartWithDefaults

`func NewGroupStartWithDefaults() *GroupStart`

NewGroupStartWithDefaults instantiates a new GroupStart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBy

`func (o *GroupStart) GetBy() string`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *GroupStart) GetByOk() (*string, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *GroupStart) SetBy(v string)`

SetBy sets By field to given value.


### GetAt

`func (o *GroupStart) GetAt() time.Time`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *GroupStart) GetAtOk() (*time.Time, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *GroupStart) SetAt(v time.Time)`

SetAt sets At field to given value.


### GetLeft

`func (o *GroupStart) GetLeft() string`

GetLeft returns the Left field if non-nil, zero value otherwise.

### GetLeftOk

`func (o *GroupStart) GetLeftOk() (*string, bool)`

GetLeftOk returns a tuple with the Left field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeft

`func (o *GroupStart) SetLeft(v string)`

SetLeft sets Left field to given value.

### HasLeft

`func (o *GroupStart) HasLeft() bool`

HasLeft returns a boolean if a field has been set.

### GetLeftReportId

`func (o *GroupStart) GetLeftReportId() string`

GetLeftReportId returns the LeftReportId field if non-nil, zero value otherwise.

### GetLeftReportIdOk

`func (o *GroupStart) GetLeftReportIdOk() (*string, bool)`

GetLeftReportIdOk returns a tuple with the LeftReportId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeftReportId

`func (o *GroupStart) SetLeftReportId(v string)`

SetLeftReportId sets LeftReportId field to given value.

### HasLeftReportId

`func (o *GroupStart) HasLeftReportId() bool`

HasLeftReportId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


