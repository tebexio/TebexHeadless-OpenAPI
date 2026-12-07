# TebexHeadless.Model.CreateBasketRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | **string** | The username of the player the basket is being created for. | [optional] 
**UsernameId** | **string** | The platform ID of the player the basket is being created for. Requires basic authentication (private key). | [optional] 
**Email** | **string** | The email address to associate with the basket. | [optional] 
**EmailImmutable** | **bool** | If true, the user will not be able to change the email address during checkout. | [optional] 
**IpAddress** | **string** | The IP address of the user the basket is being created for. Must be a valid IPv4 or IPv6 address. Requires basic authentication (private key). | [optional] 
**CompleteUrl** | **string** | A URL the user can return to when checkout is completed. | [optional] 
**CancelUrl** | **string** | A URL the user can return to when cancelling checkout. | [optional] 
**Custom** | **Object** | Custom data you wish to associate with the basket. This data will be included with webhook responses and GET requests associated with the Basket. | [optional] 
**CompleteAutoRedirect** | **bool** | True if the user should automatically be redirected to the relevant complete/cancel URL | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

