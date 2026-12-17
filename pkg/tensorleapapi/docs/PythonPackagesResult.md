# PythonPackagesResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Kind** | [**PythonPackagesResultKind**](PythonPackagesResultKind.md) |  | 
**Folder** | **string** |  | 
**PythonVersion** | **string** |  | 
**Platform** | **string** |  | 
**WheelCount** | Pointer to **float64** |  | [optional] 
**Missing** | Pointer to [**[]PythonPackagesMissing**](PythonPackagesMissing.md) |  | [optional] 
**WrongPlatform** | Pointer to [**[]PythonPackagesWrongPlatform**](PythonPackagesWrongPlatform.md) |  | [optional] 
**Collisions** | Pointer to [**[]PythonPackagesCollision**](PythonPackagesCollision.md) |  | [optional] 
**Index** | Pointer to **string** |  | [optional] 
**DownloadCommand** | Pointer to **string** |  | [optional] 
**Truncated** | Pointer to **float64** |  | [optional] 

## Methods

### NewPythonPackagesResult

`func NewPythonPackagesResult(kind PythonPackagesResultKind, folder string, pythonVersion string, platform string, ) *PythonPackagesResult`

NewPythonPackagesResult instantiates a new PythonPackagesResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPythonPackagesResultWithDefaults

`func NewPythonPackagesResultWithDefaults() *PythonPackagesResult`

NewPythonPackagesResultWithDefaults instantiates a new PythonPackagesResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKind

`func (o *PythonPackagesResult) GetKind() PythonPackagesResultKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *PythonPackagesResult) GetKindOk() (*PythonPackagesResultKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *PythonPackagesResult) SetKind(v PythonPackagesResultKind)`

SetKind sets Kind field to given value.


### GetFolder

`func (o *PythonPackagesResult) GetFolder() string`

GetFolder returns the Folder field if non-nil, zero value otherwise.

### GetFolderOk

`func (o *PythonPackagesResult) GetFolderOk() (*string, bool)`

GetFolderOk returns a tuple with the Folder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolder

`func (o *PythonPackagesResult) SetFolder(v string)`

SetFolder sets Folder field to given value.


### GetPythonVersion

`func (o *PythonPackagesResult) GetPythonVersion() string`

GetPythonVersion returns the PythonVersion field if non-nil, zero value otherwise.

### GetPythonVersionOk

`func (o *PythonPackagesResult) GetPythonVersionOk() (*string, bool)`

GetPythonVersionOk returns a tuple with the PythonVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPythonVersion

`func (o *PythonPackagesResult) SetPythonVersion(v string)`

SetPythonVersion sets PythonVersion field to given value.


### GetPlatform

`func (o *PythonPackagesResult) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PythonPackagesResult) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PythonPackagesResult) SetPlatform(v string)`

SetPlatform sets Platform field to given value.


### GetWheelCount

`func (o *PythonPackagesResult) GetWheelCount() float64`

GetWheelCount returns the WheelCount field if non-nil, zero value otherwise.

### GetWheelCountOk

`func (o *PythonPackagesResult) GetWheelCountOk() (*float64, bool)`

GetWheelCountOk returns a tuple with the WheelCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWheelCount

`func (o *PythonPackagesResult) SetWheelCount(v float64)`

SetWheelCount sets WheelCount field to given value.

### HasWheelCount

`func (o *PythonPackagesResult) HasWheelCount() bool`

HasWheelCount returns a boolean if a field has been set.

### GetMissing

`func (o *PythonPackagesResult) GetMissing() []PythonPackagesMissing`

GetMissing returns the Missing field if non-nil, zero value otherwise.

### GetMissingOk

`func (o *PythonPackagesResult) GetMissingOk() (*[]PythonPackagesMissing, bool)`

GetMissingOk returns a tuple with the Missing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissing

`func (o *PythonPackagesResult) SetMissing(v []PythonPackagesMissing)`

SetMissing sets Missing field to given value.

### HasMissing

`func (o *PythonPackagesResult) HasMissing() bool`

HasMissing returns a boolean if a field has been set.

### GetWrongPlatform

`func (o *PythonPackagesResult) GetWrongPlatform() []PythonPackagesWrongPlatform`

GetWrongPlatform returns the WrongPlatform field if non-nil, zero value otherwise.

### GetWrongPlatformOk

`func (o *PythonPackagesResult) GetWrongPlatformOk() (*[]PythonPackagesWrongPlatform, bool)`

GetWrongPlatformOk returns a tuple with the WrongPlatform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWrongPlatform

`func (o *PythonPackagesResult) SetWrongPlatform(v []PythonPackagesWrongPlatform)`

SetWrongPlatform sets WrongPlatform field to given value.

### HasWrongPlatform

`func (o *PythonPackagesResult) HasWrongPlatform() bool`

HasWrongPlatform returns a boolean if a field has been set.

### GetCollisions

`func (o *PythonPackagesResult) GetCollisions() []PythonPackagesCollision`

GetCollisions returns the Collisions field if non-nil, zero value otherwise.

### GetCollisionsOk

`func (o *PythonPackagesResult) GetCollisionsOk() (*[]PythonPackagesCollision, bool)`

GetCollisionsOk returns a tuple with the Collisions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollisions

`func (o *PythonPackagesResult) SetCollisions(v []PythonPackagesCollision)`

SetCollisions sets Collisions field to given value.

### HasCollisions

`func (o *PythonPackagesResult) HasCollisions() bool`

HasCollisions returns a boolean if a field has been set.

### GetIndex

`func (o *PythonPackagesResult) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *PythonPackagesResult) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *PythonPackagesResult) SetIndex(v string)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *PythonPackagesResult) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetDownloadCommand

`func (o *PythonPackagesResult) GetDownloadCommand() string`

GetDownloadCommand returns the DownloadCommand field if non-nil, zero value otherwise.

### GetDownloadCommandOk

`func (o *PythonPackagesResult) GetDownloadCommandOk() (*string, bool)`

GetDownloadCommandOk returns a tuple with the DownloadCommand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadCommand

`func (o *PythonPackagesResult) SetDownloadCommand(v string)`

SetDownloadCommand sets DownloadCommand field to given value.

### HasDownloadCommand

`func (o *PythonPackagesResult) HasDownloadCommand() bool`

HasDownloadCommand returns a boolean if a field has been set.

### GetTruncated

`func (o *PythonPackagesResult) GetTruncated() float64`

GetTruncated returns the Truncated field if non-nil, zero value otherwise.

### GetTruncatedOk

`func (o *PythonPackagesResult) GetTruncatedOk() (*float64, bool)`

GetTruncatedOk returns a tuple with the Truncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTruncated

`func (o *PythonPackagesResult) SetTruncated(v float64)`

SetTruncated sets Truncated field to given value.

### HasTruncated

`func (o *PythonPackagesResult) HasTruncated() bool`

HasTruncated returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


