# TebexHeadless.Model.Basket

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | [optional] 
**Ident** | **string** |  | [optional] 
**Complete** | **bool** |  | [optional] 
**Email** | **string** |  | [optional] 
**Username** | **string** |  | [optional] 
**Coupons** | [**List&lt;Coupon&gt;**](Coupon.md) |  | [optional] 
**Giftcards** | [**List&lt;GiftCard&gt;**](GiftCard.md) |  | [optional] 
**CreatorCode** | **string** | The creator code is used to share a percentage of the payment with another party. See more about creator codes at https://docs.tebex.io/creators/tebex-control-panel/engagement/creator-codes | [optional] 
**CancelUrl** | **string** |  | [optional] 
**CompleteUrl** | **string** |  | [optional] 
**CompleteAutoRedirect** | **bool** |  | [optional] 
**Country** | **string** | A two-character country code | [optional] 
**Ip** | **string** |  | [optional] 
**UsernameId** | **int** |  | [optional] 
**BasePrice** | **float** |  | [optional] 
**SalesTax** | **float** |  | [optional] 
**TotalPrice** | **float** |  | [optional] 
**Currency** | **string** | A 3 character currency code | [optional] 
**Packages** | [**List&lt;BasketPackage&gt;**](BasketPackage.md) |  | [optional] 
**Custom** | **Object** |  | [optional] 
**Links** | [**BasketLinks**](BasketLinks.md) |  | [optional] 
**MilestoneSummary** | [**BasketMilestoneSummary**](BasketMilestoneSummary.md) | Only returned by &#x60;getBasket&#x60;, when the basket has a player and the store has an active Milestones program. | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

