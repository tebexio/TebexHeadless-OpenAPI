# MilestoneProgram

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int32** |  | 
**Name** | **string** |  | 
**Description** | **NullableString** |  | 
**PointTerm** | **string** | What the store calls its points, for display. | 
**BaseEarningRate** | **NullableFloat32** | Points earned per unit of the store&#39;s currency spent. Null only if the program has no configuration in effect yet. | 
**IncludeFreePackages** | **NullableBool** | Whether free packages earn points. Null only if the program has no configuration in effect yet. | 
**FreePackagePoints** | **NullableInt32** | Points earned for each free package when &#x60;include_free_packages&#x60; is true. Null only if the program has no configuration in effect yet. | 
**StartTime** | **NullableTime** | When the program starts. Null means it has no start date. | 
**ExpireTime** | **NullableTime** | When the program ends. Null means it has no end date. | 
**Status** | **string** | The program&#39;s status. Always &#x60;active&#x60; on these endpoints, which only return the active program. | 
**RollingPeriod** | **NullableString** | How often points reset. Null for a one-off campaign that ends at the end of its month instead of rolling over. | 
**CurrentPeriodStart** | **time.Time** | Start of the current period (UTC). Points and claims count from here. This can be partway through a month if the store reset points. | 
**NextPeriodStart** | **NullableTime** | When points next reset (UTC). Null when &#x60;rolling_period&#x60; is null. | 
**Milestones** | [**[]Milestone**](Milestone.md) | The program&#39;s milestones, sorted by &#x60;point_threshold&#x60;, lowest first. Empty if the program has no configuration in effect yet. | 

## Methods

### NewMilestoneProgram

`func NewMilestoneProgram(id int32, name string, description NullableString, pointTerm string, baseEarningRate NullableFloat32, includeFreePackages NullableBool, freePackagePoints NullableInt32, startTime NullableTime, expireTime NullableTime, status string, rollingPeriod NullableString, currentPeriodStart time.Time, nextPeriodStart NullableTime, milestones []Milestone, ) *MilestoneProgram`

NewMilestoneProgram instantiates a new MilestoneProgram object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMilestoneProgramWithDefaults

`func NewMilestoneProgramWithDefaults() *MilestoneProgram`

NewMilestoneProgramWithDefaults instantiates a new MilestoneProgram object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MilestoneProgram) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MilestoneProgram) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MilestoneProgram) SetId(v int32)`

SetId sets Id field to given value.


### GetName

`func (o *MilestoneProgram) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MilestoneProgram) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MilestoneProgram) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *MilestoneProgram) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MilestoneProgram) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MilestoneProgram) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *MilestoneProgram) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *MilestoneProgram) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetPointTerm

`func (o *MilestoneProgram) GetPointTerm() string`

GetPointTerm returns the PointTerm field if non-nil, zero value otherwise.

### GetPointTermOk

`func (o *MilestoneProgram) GetPointTermOk() (*string, bool)`

GetPointTermOk returns a tuple with the PointTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointTerm

`func (o *MilestoneProgram) SetPointTerm(v string)`

SetPointTerm sets PointTerm field to given value.


### GetBaseEarningRate

`func (o *MilestoneProgram) GetBaseEarningRate() float32`

GetBaseEarningRate returns the BaseEarningRate field if non-nil, zero value otherwise.

### GetBaseEarningRateOk

`func (o *MilestoneProgram) GetBaseEarningRateOk() (*float32, bool)`

GetBaseEarningRateOk returns a tuple with the BaseEarningRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseEarningRate

`func (o *MilestoneProgram) SetBaseEarningRate(v float32)`

SetBaseEarningRate sets BaseEarningRate field to given value.


### SetBaseEarningRateNil

`func (o *MilestoneProgram) SetBaseEarningRateNil(b bool)`

 SetBaseEarningRateNil sets the value for BaseEarningRate to be an explicit nil

### UnsetBaseEarningRate
`func (o *MilestoneProgram) UnsetBaseEarningRate()`

UnsetBaseEarningRate ensures that no value is present for BaseEarningRate, not even an explicit nil
### GetIncludeFreePackages

`func (o *MilestoneProgram) GetIncludeFreePackages() bool`

GetIncludeFreePackages returns the IncludeFreePackages field if non-nil, zero value otherwise.

### GetIncludeFreePackagesOk

`func (o *MilestoneProgram) GetIncludeFreePackagesOk() (*bool, bool)`

GetIncludeFreePackagesOk returns a tuple with the IncludeFreePackages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeFreePackages

`func (o *MilestoneProgram) SetIncludeFreePackages(v bool)`

SetIncludeFreePackages sets IncludeFreePackages field to given value.


### SetIncludeFreePackagesNil

`func (o *MilestoneProgram) SetIncludeFreePackagesNil(b bool)`

 SetIncludeFreePackagesNil sets the value for IncludeFreePackages to be an explicit nil

### UnsetIncludeFreePackages
`func (o *MilestoneProgram) UnsetIncludeFreePackages()`

UnsetIncludeFreePackages ensures that no value is present for IncludeFreePackages, not even an explicit nil
### GetFreePackagePoints

`func (o *MilestoneProgram) GetFreePackagePoints() int32`

GetFreePackagePoints returns the FreePackagePoints field if non-nil, zero value otherwise.

### GetFreePackagePointsOk

`func (o *MilestoneProgram) GetFreePackagePointsOk() (*int32, bool)`

GetFreePackagePointsOk returns a tuple with the FreePackagePoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFreePackagePoints

`func (o *MilestoneProgram) SetFreePackagePoints(v int32)`

SetFreePackagePoints sets FreePackagePoints field to given value.


### SetFreePackagePointsNil

`func (o *MilestoneProgram) SetFreePackagePointsNil(b bool)`

 SetFreePackagePointsNil sets the value for FreePackagePoints to be an explicit nil

### UnsetFreePackagePoints
`func (o *MilestoneProgram) UnsetFreePackagePoints()`

UnsetFreePackagePoints ensures that no value is present for FreePackagePoints, not even an explicit nil
### GetStartTime

`func (o *MilestoneProgram) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *MilestoneProgram) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *MilestoneProgram) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.


### SetStartTimeNil

`func (o *MilestoneProgram) SetStartTimeNil(b bool)`

 SetStartTimeNil sets the value for StartTime to be an explicit nil

### UnsetStartTime
`func (o *MilestoneProgram) UnsetStartTime()`

UnsetStartTime ensures that no value is present for StartTime, not even an explicit nil
### GetExpireTime

`func (o *MilestoneProgram) GetExpireTime() time.Time`

GetExpireTime returns the ExpireTime field if non-nil, zero value otherwise.

### GetExpireTimeOk

`func (o *MilestoneProgram) GetExpireTimeOk() (*time.Time, bool)`

GetExpireTimeOk returns a tuple with the ExpireTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireTime

`func (o *MilestoneProgram) SetExpireTime(v time.Time)`

SetExpireTime sets ExpireTime field to given value.


### SetExpireTimeNil

`func (o *MilestoneProgram) SetExpireTimeNil(b bool)`

 SetExpireTimeNil sets the value for ExpireTime to be an explicit nil

### UnsetExpireTime
`func (o *MilestoneProgram) UnsetExpireTime()`

UnsetExpireTime ensures that no value is present for ExpireTime, not even an explicit nil
### GetStatus

`func (o *MilestoneProgram) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MilestoneProgram) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MilestoneProgram) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetRollingPeriod

`func (o *MilestoneProgram) GetRollingPeriod() string`

GetRollingPeriod returns the RollingPeriod field if non-nil, zero value otherwise.

### GetRollingPeriodOk

`func (o *MilestoneProgram) GetRollingPeriodOk() (*string, bool)`

GetRollingPeriodOk returns a tuple with the RollingPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRollingPeriod

`func (o *MilestoneProgram) SetRollingPeriod(v string)`

SetRollingPeriod sets RollingPeriod field to given value.


### SetRollingPeriodNil

`func (o *MilestoneProgram) SetRollingPeriodNil(b bool)`

 SetRollingPeriodNil sets the value for RollingPeriod to be an explicit nil

### UnsetRollingPeriod
`func (o *MilestoneProgram) UnsetRollingPeriod()`

UnsetRollingPeriod ensures that no value is present for RollingPeriod, not even an explicit nil
### GetCurrentPeriodStart

`func (o *MilestoneProgram) GetCurrentPeriodStart() time.Time`

GetCurrentPeriodStart returns the CurrentPeriodStart field if non-nil, zero value otherwise.

### GetCurrentPeriodStartOk

`func (o *MilestoneProgram) GetCurrentPeriodStartOk() (*time.Time, bool)`

GetCurrentPeriodStartOk returns a tuple with the CurrentPeriodStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPeriodStart

`func (o *MilestoneProgram) SetCurrentPeriodStart(v time.Time)`

SetCurrentPeriodStart sets CurrentPeriodStart field to given value.


### GetNextPeriodStart

`func (o *MilestoneProgram) GetNextPeriodStart() time.Time`

GetNextPeriodStart returns the NextPeriodStart field if non-nil, zero value otherwise.

### GetNextPeriodStartOk

`func (o *MilestoneProgram) GetNextPeriodStartOk() (*time.Time, bool)`

GetNextPeriodStartOk returns a tuple with the NextPeriodStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPeriodStart

`func (o *MilestoneProgram) SetNextPeriodStart(v time.Time)`

SetNextPeriodStart sets NextPeriodStart field to given value.


### SetNextPeriodStartNil

`func (o *MilestoneProgram) SetNextPeriodStartNil(b bool)`

 SetNextPeriodStartNil sets the value for NextPeriodStart to be an explicit nil

### UnsetNextPeriodStart
`func (o *MilestoneProgram) UnsetNextPeriodStart()`

UnsetNextPeriodStart ensures that no value is present for NextPeriodStart, not even an explicit nil
### GetMilestones

`func (o *MilestoneProgram) GetMilestones() []Milestone`

GetMilestones returns the Milestones field if non-nil, zero value otherwise.

### GetMilestonesOk

`func (o *MilestoneProgram) GetMilestonesOk() (*[]Milestone, bool)`

GetMilestonesOk returns a tuple with the Milestones field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMilestones

`func (o *MilestoneProgram) SetMilestones(v []Milestone)`

SetMilestones sets Milestones field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


