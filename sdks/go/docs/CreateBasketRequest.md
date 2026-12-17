# CreateBasketRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | Pointer to **string** | The username of the player the basket is being created for. | [optional] 
**UsernameId** | Pointer to **string** | The platform ID of the player the basket is being created for. Requires basic authentication (private key). | [optional] 
**Email** | Pointer to **string** | The email address to associate with the basket. | [optional] 
**EmailImmutable** | Pointer to **bool** | If true, the user will not be able to change the email address during checkout. | [optional] 
**IpAddress** | Pointer to **string** | The IP address of the user the basket is being created for. Must be a valid IPv4 or IPv6 address. Requires basic authentication (private key). | [optional] 
**CompleteUrl** | Pointer to **string** | A URL the user can return to when checkout is completed. | [optional] 
**CancelUrl** | Pointer to **string** | A URL the user can return to when cancelling checkout. | [optional] 
**Custom** | Pointer to **map[string]interface{}** | Custom data you wish to associate with the basket. This data will be included with webhook responses and GET requests associated with the Basket. | [optional] 
**CompleteAutoRedirect** | Pointer to **bool** | True if the user should automatically be redirected to the relevant complete/cancel URL | [optional] 

## Methods

### NewCreateBasketRequest

`func NewCreateBasketRequest() *CreateBasketRequest`

NewCreateBasketRequest instantiates a new CreateBasketRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateBasketRequestWithDefaults

`func NewCreateBasketRequestWithDefaults() *CreateBasketRequest`

NewCreateBasketRequestWithDefaults instantiates a new CreateBasketRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *CreateBasketRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CreateBasketRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CreateBasketRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *CreateBasketRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetUsernameId

`func (o *CreateBasketRequest) GetUsernameId() string`

GetUsernameId returns the UsernameId field if non-nil, zero value otherwise.

### GetUsernameIdOk

`func (o *CreateBasketRequest) GetUsernameIdOk() (*string, bool)`

GetUsernameIdOk returns a tuple with the UsernameId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsernameId

`func (o *CreateBasketRequest) SetUsernameId(v string)`

SetUsernameId sets UsernameId field to given value.

### HasUsernameId

`func (o *CreateBasketRequest) HasUsernameId() bool`

HasUsernameId returns a boolean if a field has been set.

### GetEmail

`func (o *CreateBasketRequest) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *CreateBasketRequest) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *CreateBasketRequest) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *CreateBasketRequest) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetEmailImmutable

`func (o *CreateBasketRequest) GetEmailImmutable() bool`

GetEmailImmutable returns the EmailImmutable field if non-nil, zero value otherwise.

### GetEmailImmutableOk

`func (o *CreateBasketRequest) GetEmailImmutableOk() (*bool, bool)`

GetEmailImmutableOk returns a tuple with the EmailImmutable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailImmutable

`func (o *CreateBasketRequest) SetEmailImmutable(v bool)`

SetEmailImmutable sets EmailImmutable field to given value.

### HasEmailImmutable

`func (o *CreateBasketRequest) HasEmailImmutable() bool`

HasEmailImmutable returns a boolean if a field has been set.

### GetIpAddress

`func (o *CreateBasketRequest) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *CreateBasketRequest) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *CreateBasketRequest) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *CreateBasketRequest) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetCompleteUrl

`func (o *CreateBasketRequest) GetCompleteUrl() string`

GetCompleteUrl returns the CompleteUrl field if non-nil, zero value otherwise.

### GetCompleteUrlOk

`func (o *CreateBasketRequest) GetCompleteUrlOk() (*string, bool)`

GetCompleteUrlOk returns a tuple with the CompleteUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompleteUrl

`func (o *CreateBasketRequest) SetCompleteUrl(v string)`

SetCompleteUrl sets CompleteUrl field to given value.

### HasCompleteUrl

`func (o *CreateBasketRequest) HasCompleteUrl() bool`

HasCompleteUrl returns a boolean if a field has been set.

### GetCancelUrl

`func (o *CreateBasketRequest) GetCancelUrl() string`

GetCancelUrl returns the CancelUrl field if non-nil, zero value otherwise.

### GetCancelUrlOk

`func (o *CreateBasketRequest) GetCancelUrlOk() (*string, bool)`

GetCancelUrlOk returns a tuple with the CancelUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelUrl

`func (o *CreateBasketRequest) SetCancelUrl(v string)`

SetCancelUrl sets CancelUrl field to given value.

### HasCancelUrl

`func (o *CreateBasketRequest) HasCancelUrl() bool`

HasCancelUrl returns a boolean if a field has been set.

### GetCustom

`func (o *CreateBasketRequest) GetCustom() map[string]interface{}`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *CreateBasketRequest) GetCustomOk() (*map[string]interface{}, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *CreateBasketRequest) SetCustom(v map[string]interface{})`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *CreateBasketRequest) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetCompleteAutoRedirect

`func (o *CreateBasketRequest) GetCompleteAutoRedirect() bool`

GetCompleteAutoRedirect returns the CompleteAutoRedirect field if non-nil, zero value otherwise.

### GetCompleteAutoRedirectOk

`func (o *CreateBasketRequest) GetCompleteAutoRedirectOk() (*bool, bool)`

GetCompleteAutoRedirectOk returns a tuple with the CompleteAutoRedirect field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompleteAutoRedirect

`func (o *CreateBasketRequest) SetCompleteAutoRedirect(v bool)`

SetCompleteAutoRedirect sets CompleteAutoRedirect field to given value.

### HasCompleteAutoRedirect

`func (o *CreateBasketRequest) HasCompleteAutoRedirect() bool`

HasCompleteAutoRedirect returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


