# Basket
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | **String** |  | [optional] [default to null] |
| **ident** | **String** |  | [optional] [default to null] |
| **complete** | **Boolean** |  | [optional] [default to null] |
| **email** | **String** |  | [optional] [default to null] |
| **username** | **String** |  | [optional] [default to null] |
| **coupons** | [**List**](Coupon.md) |  | [optional] [default to null] |
| **giftcards** | [**List**](GiftCard.md) |  | [optional] [default to null] |
| **creator\_code** | **String** | The creator code is used to share a percentage of the payment with another party. See more about creator codes at https://docs.tebex.io/creators/tebex-control-panel/engagement/creator-codes | [optional] [default to null] |
| **cancel\_url** | **String** |  | [optional] [default to null] |
| **complete\_url** | **String** |  | [optional] [default to null] |
| **complete\_auto\_redirect** | **Boolean** |  | [optional] [default to null] |
| **country** | **String** | A two-character country code | [optional] [default to null] |
| **ip** | **String** |  | [optional] [default to null] |
| **username\_id** | **Integer** |  | [optional] [default to null] |
| **base\_price** | **Float** |  | [optional] [default to null] |
| **sales\_tax** | **Float** |  | [optional] [default to null] |
| **total\_price** | **Float** |  | [optional] [default to null] |
| **currency** | **String** | A 3 character currency code | [optional] [default to null] |
| **packages** | [**List**](BasketPackage.md) |  | [optional] [default to null] |
| **custom** | [**Object**](.md) |  | [optional] [default to null] |
| **links** | [**BasketLinks**](BasketLinks.md) |  | [optional] [default to null] |
| **milestone\_summary** | [**BasketMilestoneSummary**](BasketMilestoneSummary.md) | Only returned by &#x60;getBasket&#x60;, when the basket has a player and the store has an active Milestones program. | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

