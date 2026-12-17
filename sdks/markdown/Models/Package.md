# Package
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | **Integer** | The package&#39;s numeric ID. For external packages this is synthetic; use &#x60;ident&#x60; instead. | [optional] [default to null] |
| **name** | **String** |  | [optional] [default to null] |
| **description** | **String** |  | [optional] [default to null] |
| **image** | **String** |  | [optional] [default to null] |
| **type** | **String** |  | [optional] [default to null] |
| **category** | [**Package_category**](Package_category.md) |  | [optional] [default to null] |
| **base\_price** | **Float** |  | [optional] [default to null] |
| **sales\_tax** | **Float** |  | [optional] [default to null] |
| **total\_price** | **Float** |  | [optional] [default to null] |
| **currency** | **String** |  | [optional] [default to null] |
| **prorate\_price** | **Float** | If this package is part of a tiered category, this is the difference on upgrade pricing from the current active tier. | [optional] [default to null] |
| **discount** | **Float** |  | [optional] [default to null] |
| **disable\_quantity** | **Boolean** |  | [optional] [default to null] |
| **disable\_gifting** | **Boolean** |  | [optional] [default to null] |
| **expiration\_date** | **Date** |  | [optional] [default to null] |
| **media** | [**List**](PackageMedia.md) |  | [optional] [default to null] |
| **order** | **Integer** |  | [optional] [default to null] |
| **slug** | **String** |  | [optional] [default to null] |
| **user\_limit** | **Integer** |  | [optional] [default to null] |
| **creator\_meta\_data** | [**Object**](.md) |  | [optional] [default to null] |
| **options** | **List** |  | [optional] [default to null] |
| **variables** | **List** |  | [optional] [default to null] |
| **created\_at** | **Date** |  | [optional] [default to null] |
| **updated\_at** | **Date** |  | [optional] [default to null] |
| **ident** | **String** | The package&#39;s string identifier, returned on every package (standard, dynamic and external). Treat it as an opaque string: store it and send it back as-is to &#x60;getPackage&#x60; and &#x60;addBasketPackage&#x60;; don&#39;t build or parse it.  It has the form &#x60;{prefix}_{categoryId}_{id}&#x60;, where &#x60;prefix&#x60; is &#x60;pkg&#x60; (standard), &#x60;dyn&#x60; (dynamic, numeric id) or &#x60;ext&#x60; (external, e.g. &#x60;ext_10_{asset-uuid}&#x60; for INTRACT, with the provider&#39;s identifier URL-encoded). | [optional] [default to null] |
| **milestone\_status** | **String** | The package&#39;s state in the store&#39;s Milestones program for the requesting player. Null when the package is not a reward in the active program (or there is no active program). Not returned on dynamic or external packages.  - &#x60;locked&#x60;: the player has not reached the reward&#39;s milestone. A locked &#x60;exclusive&#x60; or &#x60;unlocked&#x60; reward can&#39;t be added to the basket; a locked &#x60;free&#x60; or &#x60;discount&#x60; reward can, at its regular price. - &#x60;available&#x60;: the milestone is reached and the reward can be used. - &#x60;claimed&#x60;: an &#x60;exclusive&#x60; reward already bought this period or held in this basket (can&#39;t be added again), or a &#x60;free&#x60; or &#x60;discount&#x60; reward whose discounted purchase is complete this period (can be added again at its regular price).  Without an authenticated basket the player is treated as having no milestones. | [optional] [default to null] |
| **vip\_status** | **String** | Deprecated alias of &#x60;milestone_status&#x60;, always the same value. Use &#x60;milestone_status&#x60;. | [optional] [default to null] |
| **purchasable** | **Boolean** | Whether the player can buy this package. Only returned when it has been worked out: when the request sets &#x60;purchasability&#x3D;true&#x60; together with &#x60;basketIdent&#x60;, or when a Milestones reward blocks the package.  - False for a locked or claimed &#x60;exclusive&#x60; reward and a locked &#x60;unlocked&#x60; reward. - With &#x60;purchasability&#x3D;true&#x60;, also false for any other package whose &#x60;milestone_status&#x60; is &#x60;locked&#x60; or &#x60;claimed&#x60;, and (for an authenticated basket) when the player&#39;s purchase limits rule it out. | [optional] [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

