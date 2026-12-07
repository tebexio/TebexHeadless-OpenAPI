

# CreateBasketRequest


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**username** | **String** | The username of the player the basket is being created for. |  [optional] |
|**usernameId** | **String** | The platform ID of the player the basket is being created for. Requires basic authentication (private key). |  [optional] |
|**email** | **String** | The email address to associate with the basket. |  [optional] |
|**emailImmutable** | **Boolean** | If true, the user will not be able to change the email address during checkout. |  [optional] |
|**ipAddress** | **String** | The IP address of the user the basket is being created for. Must be a valid IPv4 or IPv6 address. Requires basic authentication (private key). |  [optional] |
|**completeUrl** | **String** | A URL the user can return to when checkout is completed. |  [optional] |
|**cancelUrl** | **String** | A URL the user can return to when cancelling checkout. |  [optional] |
|**custom** | **Object** | Custom data you wish to associate with the basket. This data will be included with webhook responses and GET requests associated with the Basket. |  [optional] |
|**completeAutoRedirect** | **Boolean** | True if the user should automatically be redirected to the relevant complete/cancel URL |  [optional] |



