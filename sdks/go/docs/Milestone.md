# Milestone

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int32** |  | 
**Name** | **string** |  | 
**ImageUrl** | **NullableString** |  | 
**PointThreshold** | **int32** | Points needed in the current period to reach this milestone. | 
**Rewards** | [**[]MilestoneReward**](MilestoneReward.md) | Rewards for reaching this milestone. Rewards whose package has been removed or disabled are left out. | 

## Methods

### NewMilestone

`func NewMilestone(id int32, name string, imageUrl NullableString, pointThreshold int32, rewards []MilestoneReward, ) *Milestone`

NewMilestone instantiates a new Milestone object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMilestoneWithDefaults

`func NewMilestoneWithDefaults() *Milestone`

NewMilestoneWithDefaults instantiates a new Milestone object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Milestone) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Milestone) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Milestone) SetId(v int32)`

SetId sets Id field to given value.


### GetName

`func (o *Milestone) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Milestone) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Milestone) SetName(v string)`

SetName sets Name field to given value.


### GetImageUrl

`func (o *Milestone) GetImageUrl() string`

GetImageUrl returns the ImageUrl field if non-nil, zero value otherwise.

### GetImageUrlOk

`func (o *Milestone) GetImageUrlOk() (*string, bool)`

GetImageUrlOk returns a tuple with the ImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageUrl

`func (o *Milestone) SetImageUrl(v string)`

SetImageUrl sets ImageUrl field to given value.


### SetImageUrlNil

`func (o *Milestone) SetImageUrlNil(b bool)`

 SetImageUrlNil sets the value for ImageUrl to be an explicit nil

### UnsetImageUrl
`func (o *Milestone) UnsetImageUrl()`

UnsetImageUrl ensures that no value is present for ImageUrl, not even an explicit nil
### GetPointThreshold

`func (o *Milestone) GetPointThreshold() int32`

GetPointThreshold returns the PointThreshold field if non-nil, zero value otherwise.

### GetPointThresholdOk

`func (o *Milestone) GetPointThresholdOk() (*int32, bool)`

GetPointThresholdOk returns a tuple with the PointThreshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointThreshold

`func (o *Milestone) SetPointThreshold(v int32)`

SetPointThreshold sets PointThreshold field to given value.


### GetRewards

`func (o *Milestone) GetRewards() []MilestoneReward`

GetRewards returns the Rewards field if non-nil, zero value otherwise.

### GetRewardsOk

`func (o *Milestone) GetRewardsOk() (*[]MilestoneReward, bool)`

GetRewardsOk returns a tuple with the Rewards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRewards

`func (o *Milestone) SetRewards(v []MilestoneReward)`

SetRewards sets Rewards field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


