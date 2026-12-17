# # CreateBasketRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**username** | **string** | The username of the player the basket is being created for. | [optional]
**username_id** | **string** | The platform ID of the player the basket is being created for. Requires basic authentication (private key). | [optional]
**email** | **string** | The email address to associate with the basket. | [optional]
**email_immutable** | **bool** | If true, the user will not be able to change the email address during checkout. | [optional]
**ip_address** | **string** | The IP address of the user the basket is being created for. Must be a valid IPv4 or IPv6 address. Requires basic authentication (private key). | [optional]
**complete_url** | **string** | A URL the user can return to when checkout is completed. | [optional]
**cancel_url** | **string** | A URL the user can return to when cancelling checkout. | [optional]
**custom** | **object** | Custom data you wish to associate with the basket. This data will be included with webhook responses and GET requests associated with the Basket. | [optional]
**complete_auto_redirect** | **bool** | True if the user should automatically be redirected to the relevant complete/cancel URL | [optional]

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
