# createBasket_request
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **username** | **String** | The username of the player the basket is being created for. | [optional] [default to null] |
| **username\_id** | **String** | The platform ID of the player the basket is being created for. Requires basic authentication (private key). | [optional] [default to null] |
| **email** | **String** | The email address to associate with the basket. | [optional] [default to null] |
| **email\_immutable** | **Boolean** | If true, the user will not be able to change the email address during checkout. | [optional] [default to null] |
| **ip\_address** | **String** | The IP address of the user the basket is being created for. Must be a valid IPv4 or IPv6 address. Requires basic authentication (private key). | [optional] [default to null] |
| **complete\_url** | **String** | A URL the user can return to when checkout is completed. | [optional] [default to null] |
| **cancel\_url** | **String** | A URL the user can return to when cancelling checkout. | [optional] [default to null] |
| **custom** | [**Object**](.md) | Custom data you wish to associate with the basket. This data will be included with webhook responses and GET requests associated with the Basket. | [optional] [default to null] |
| **complete\_auto\_redirect** | **Boolean** | True if the user should automatically be redirected to the relevant complete/cancel URL | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

