# MilestoneReward

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int32** |  | 
**MilestoneId** | **int32** | The milestone this reward belongs to. | 
**PackageId** | **int32** | The numeric ID of the rewarded package. | 
**Type** | **string** | What reaching the milestone gives the player:  - &#x60;free&#x60;: the package is free, once per period. - &#x60;unlocked&#x60;: the package can only be bought once the milestone is reached. - &#x60;exclusive&#x60;: the package can only be bought once the milestone is reached, and only once per period. - &#x60;discount&#x60;: a partial discount of &#x60;discount_percentage&#x60;, once per period. Can&#39;t be set up in the control panel; only returned for older rewards. | 
**DiscountPercentage** | **NullableFloat32** | The discount on the package, as a percentage. 100 for &#x60;free&#x60;, the discount for &#x60;discount&#x60;, null for &#x60;unlocked&#x60; and &#x60;exclusive&#x60;. | 

## Methods

### NewMilestoneReward

`func NewMilestoneReward(id int32, milestoneId int32, packageId int32, type_ string, discountPercentage NullableFloat32, ) *MilestoneReward`

NewMilestoneReward instantiates a new MilestoneReward object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMilestoneRewardWithDefaults

`func NewMilestoneRewardWithDefaults() *MilestoneReward`

NewMilestoneRewardWithDefaults instantiates a new MilestoneReward object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MilestoneReward) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MilestoneReward) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MilestoneReward) SetId(v int32)`

SetId sets Id field to given value.


### GetMilestoneId

`func (o *MilestoneReward) GetMilestoneId() int32`

GetMilestoneId returns the MilestoneId field if non-nil, zero value otherwise.

### GetMilestoneIdOk

`func (o *MilestoneReward) GetMilestoneIdOk() (*int32, bool)`

GetMilestoneIdOk returns a tuple with the MilestoneId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMilestoneId

`func (o *MilestoneReward) SetMilestoneId(v int32)`

SetMilestoneId sets MilestoneId field to given value.


### GetPackageId

`func (o *MilestoneReward) GetPackageId() int32`

GetPackageId returns the PackageId field if non-nil, zero value otherwise.

### GetPackageIdOk

`func (o *MilestoneReward) GetPackageIdOk() (*int32, bool)`

GetPackageIdOk returns a tuple with the PackageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackageId

`func (o *MilestoneReward) SetPackageId(v int32)`

SetPackageId sets PackageId field to given value.


### GetType

`func (o *MilestoneReward) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MilestoneReward) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MilestoneReward) SetType(v string)`

SetType sets Type field to given value.


### GetDiscountPercentage

`func (o *MilestoneReward) GetDiscountPercentage() float32`

GetDiscountPercentage returns the DiscountPercentage field if non-nil, zero value otherwise.

### GetDiscountPercentageOk

`func (o *MilestoneReward) GetDiscountPercentageOk() (*float32, bool)`

GetDiscountPercentageOk returns a tuple with the DiscountPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountPercentage

`func (o *MilestoneReward) SetDiscountPercentage(v float32)`

SetDiscountPercentage sets DiscountPercentage field to given value.


### SetDiscountPercentageNil

`func (o *MilestoneReward) SetDiscountPercentageNil(b bool)`

 SetDiscountPercentageNil sets the value for DiscountPercentage to be an explicit nil

### UnsetDiscountPercentage
`func (o *MilestoneReward) UnsetDiscountPercentage()`

UnsetDiscountPercentage ensures that no value is present for DiscountPercentage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


