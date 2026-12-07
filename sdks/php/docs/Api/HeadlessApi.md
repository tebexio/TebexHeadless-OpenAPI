# TebexHeadless\HeadlessApi

All URIs are relative to https://headless.tebex.io/api/accounts/YOUR_PUBLIC_TOKEN, except if the operation defines another base path.

| Method | HTTP request | Description |
| ------------- | ------------- | ------------- |
| [**applyCoupon()**](HeadlessApi.md#applyCoupon) | **POST** /baskets/{basketIdent}/coupons | Apply a coupon |
| [**applyCreatorCode()**](HeadlessApi.md#applyCreatorCode) | **POST** /baskets/{basketIdent}/creator-codes | Apply a creator code |
| [**applyGiftCard()**](HeadlessApi.md#applyGiftCard) | **POST** /baskets/{basketIdent}/giftcards | Apply a gift card |
| [**createBasket()**](HeadlessApi.md#createBasket) | **POST** /baskets | Create a new basket |
| [**createDynamicPackage()**](HeadlessApi.md#createDynamicPackage) | **PUT** /baskets/{basketIdent}/dynamic-packages | Add packages to a dynamic category for a basket. |
| [**getAllPackages()**](HeadlessApi.md#getAllPackages) | **GET** /packages | Get all packages |
| [**getAllPackagesWithAuthedIP()**](HeadlessApi.md#getAllPackagesWithAuthedIP) | **GET** /packages?ipAddress&#x3D;{ipAddress} | Get packages |
| [**getAllPackagesWithAuthedIPAndBasket()**](HeadlessApi.md#getAllPackagesWithAuthedIPAndBasket) | **GET** /packages?ipAddress&#x3D;{ipAddress}&amp;basketIdent&#x3D;{basketIdent} | Get packages available for IP and basket |
| [**getBasket()**](HeadlessApi.md#getBasket) | **GET** /baskets/{basketIdent} | Get a basket |
| [**getBasketAuthUrl()**](HeadlessApi.md#getBasketAuthUrl) | **GET** /baskets/{basketIdent}/auth?returnUrl&#x3D;{returnUrl} | Get auth links for basket |
| [**getCategories()**](HeadlessApi.md#getCategories) | **GET** /categories | Get all categories |
| [**getCategoriesIncludePackages()**](HeadlessApi.md#getCategoriesIncludePackages) | **GET** /categories?includePackages&#x3D;1 | Gets all categories and packages |
| [**getCategory()**](HeadlessApi.md#getCategory) | **GET** /categories/{categoryId} | Get specific category |
| [**getCategoryIncludeDynamicPackages()**](HeadlessApi.md#getCategoryIncludeDynamicPackages) | **GET** /categories/{categoryId}?includePackages&#x3D;1&amp;basketIdent&#x3D;{basketIdent} | Gets a specific category including packages, populating a dynamic category for the given basket. |
| [**getCategoryIncludePackages()**](HeadlessApi.md#getCategoryIncludePackages) | **GET** /categories/{categoryId}?includePackages&#x3D;1 | Get a category with all packages |
| [**getCommunityGoal()**](HeadlessApi.md#getCommunityGoal) | **GET** /community-goals/{communityGoalId} | Get a community goal. |
| [**getCommunityGoals()**](HeadlessApi.md#getCommunityGoals) | **GET** /community-goals | Get the webstore&#39;s community goals. |
| [**getCustomPages()**](HeadlessApi.md#getCustomPages) | **GET** /pages | Get custom pages defined for the webstore. |
| [**getDynamicCategories()**](HeadlessApi.md#getDynamicCategories) | **GET** /categories?includePackages&#x3D;1&amp;basketIdent&#x3D;{basketIdent} | Get Dynamic Categories |
| [**getMilestoneProgram()**](HeadlessApi.md#getMilestoneProgram) | **GET** /milestones/program | Get the webstore&#39;s active Milestones program. |
| [**getMilestoneProgress()**](HeadlessApi.md#getMilestoneProgress) | **GET** /baskets/{basketIdent}/milestones/progress | Get the basket player&#39;s Milestones progress. |
| [**getPackage()**](HeadlessApi.md#getPackage) | **GET** /packages/{packageId} | Get package |
| [**getPackagesForBasket()**](HeadlessApi.md#getPackagesForBasket) | **GET** /packages?basketIdent&#x3D;{basketIdent} | Get packages available for basket |
| [**getRecentPayments()**](HeadlessApi.md#getRecentPayments) | **GET** /recent-payments | Get the webstore&#39;s recent payments. |
| [**getSales()**](HeadlessApi.md#getSales) | **GET** /sales | Get the webstore&#39;s active sales. |
| [**getSidebar()**](HeadlessApi.md#getSidebar) | **GET** /sidebar | Retrieves the available sidebar modules. |
| [**getTopCustomer()**](HeadlessApi.md#getTopCustomer) | **GET** /top-customers | Get the webstore&#39;s top customer. |
| [**getUserTieredCategories()**](HeadlessApi.md#getUserTieredCategories) | **GET** /categories?usernameId&#x3D;{usernameId}&amp;includePackages&#x3D;1 | Get user&#39;s tiered categories |
| [**getWebstore()**](HeadlessApi.md#getWebstore) | **GET** / | Get the webstore&#39;s information |
| [**removeCoupon()**](HeadlessApi.md#removeCoupon) | **POST** /baskets/{basketIdent}/coupons/remove | Remove a coupon from the basket. |
| [**removeCreatorCode()**](HeadlessApi.md#removeCreatorCode) | **POST** /baskets/{basketIdent}/creator-codes/remove | Removes the creator code from the basket. |
| [**removeGiftCard()**](HeadlessApi.md#removeGiftCard) | **POST** /baskets/{basketIdent}/giftcards/remove | Remove a gift card from the basket. |
| [**updateTier()**](HeadlessApi.md#updateTier) | **PATCH** /tiers/{tierId} | Update user&#39;s tier to a new package |


## `applyCoupon()`

```php
applyCoupon($basket_ident, $apply_coupon_request): \TebexHeadless\Model\ApplyCoupon200Response
```

Apply a coupon

Applies a coupon to a basket.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$apply_coupon_request = new \TebexHeadless\Model\ApplyCouponRequest(); // \TebexHeadless\Model\ApplyCouponRequest | Provide a `coupon_code` to apply to the basket.

try {
    $result = $apiInstance->applyCoupon($basket_ident, $apply_coupon_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->applyCoupon: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **apply_coupon_request** | [**\TebexHeadless\Model\ApplyCouponRequest**](../Model/ApplyCouponRequest.md)| Provide a &#x60;coupon_code&#x60; to apply to the basket. | [optional] |

### Return type

[**\TebexHeadless\Model\ApplyCoupon200Response**](../Model/ApplyCoupon200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `applyCreatorCode()`

```php
applyCreatorCode($basket_ident, $apply_creator_code_request): \TebexHeadless\Model\ApplyCreatorCode200Response
```

Apply a creator code

Applies a creator code to a basket.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$apply_creator_code_request = new \TebexHeadless\Model\ApplyCreatorCodeRequest(); // \TebexHeadless\Model\ApplyCreatorCodeRequest | Provide a `creator_code` to apply to the basket.

try {
    $result = $apiInstance->applyCreatorCode($basket_ident, $apply_creator_code_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->applyCreatorCode: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **apply_creator_code_request** | [**\TebexHeadless\Model\ApplyCreatorCodeRequest**](../Model/ApplyCreatorCodeRequest.md)| Provide a &#x60;creator_code&#x60; to apply to the basket. | [optional] |

### Return type

[**\TebexHeadless\Model\ApplyCreatorCode200Response**](../Model/ApplyCreatorCode200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `applyGiftCard()`

```php
applyGiftCard($basket_ident, $gift_card): \TebexHeadless\Model\ApplyGiftCard200Response
```

Apply a gift card

Applies a gift card to the basket.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$gift_card = new \TebexHeadless\Model\GiftCard(); // \TebexHeadless\Model\GiftCard | Provide a `card_number` to apply to the basket.

try {
    $result = $apiInstance->applyGiftCard($basket_ident, $gift_card);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->applyGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **gift_card** | [**\TebexHeadless\Model\GiftCard**](../Model/GiftCard.md)| Provide a &#x60;card_number&#x60; to apply to the basket. | [optional] |

### Return type

[**\TebexHeadless\Model\ApplyGiftCard200Response**](../Model/ApplyGiftCard200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `createBasket()`

```php
createBasket($create_basket_request): \TebexHeadless\Model\BasketResponse
```

Create a new basket

Creates a new basket for use during checkout.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$create_basket_request = new \TebexHeadless\Model\CreateBasketRequest(); // \TebexHeadless\Model\CreateBasketRequest

try {
    $result = $apiInstance->createBasket($create_basket_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->createBasket: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **create_basket_request** | [**\TebexHeadless\Model\CreateBasketRequest**](../Model/CreateBasketRequest.md)|  | [optional] |

### Return type

[**\TebexHeadless\Model\BasketResponse**](../Model/BasketResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `createDynamicPackage()`

```php
createDynamicPackage($basket_ident, $dynamic_packages_request): \TebexHeadless\Model\DynamicPackagesResponse
```

Add packages to a dynamic category for a basket.

Populates a dynamic category with custom packages for the given basket. Dynamic categories are created in the creator panel with the type `dynamic`, and are typically populated in response to a `basket.authenticated` webhook.  Requires basic auth: the username is the webstore identifier and the password is the account's checkout API key.  Once created, the packages can be fetched using the category endpoints with both `includePackages=1` and `basketIdent` provided.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$dynamic_packages_request = new \TebexHeadless\Model\DynamicPackagesRequest(); // \TebexHeadless\Model\DynamicPackagesRequest

try {
    $result = $apiInstance->createDynamicPackage($basket_ident, $dynamic_packages_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->createDynamicPackage: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **dynamic_packages_request** | [**\TebexHeadless\Model\DynamicPackagesRequest**](../Model/DynamicPackagesRequest.md)|  | [optional] |

### Return type

[**\TebexHeadless\Model\DynamicPackagesResponse**](../Model/DynamicPackagesResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getAllPackages()`

```php
getAllPackages(): \TebexHeadless\Model\PackageResponse
```

Get all packages

Gets all packages from a webstore.  Note: this endpoint does not support packages belonging to dynamic categories. Use the category endpoints with `includePackages=1` and `basketIdent` to fetch dynamic packages.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getAllPackages();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getAllPackages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\PackageResponse**](../Model/PackageResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getAllPackagesWithAuthedIP()`

```php
getAllPackagesWithAuthedIP($ip_address): \TebexHeadless\Model\PackageResponse
```

Get packages

Gets all packages from a webstore.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$ip_address = 127.0.0.1; // string | An IP address can be provided with authenticated requests

try {
    $result = $apiInstance->getAllPackagesWithAuthedIP($ip_address);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getAllPackagesWithAuthedIP: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **ip_address** | **string**| An IP address can be provided with authenticated requests | |

### Return type

[**\TebexHeadless\Model\PackageResponse**](../Model/PackageResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getAllPackagesWithAuthedIPAndBasket()`

```php
getAllPackagesWithAuthedIPAndBasket($basket_ident, $ip_address): \TebexHeadless\Model\PackageResponse
```

Get packages available for IP and basket

Gets all packages from a webstore.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$ip_address = 127.0.0.1; // string | An IP address can be provided with authenticated requests.

try {
    $result = $apiInstance->getAllPackagesWithAuthedIPAndBasket($basket_ident, $ip_address);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getAllPackagesWithAuthedIPAndBasket: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **ip_address** | **string**| An IP address can be provided with authenticated requests. | |

### Return type

[**\TebexHeadless\Model\PackageResponse**](../Model/PackageResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getBasket()`

```php
getBasket($basket_ident): \TebexHeadless\Model\BasketResponse
```

Get a basket

Gets a basket associated with the provided identifier.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.

try {
    $result = $apiInstance->getBasket($basket_ident);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getBasket: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |

### Return type

[**\TebexHeadless\Model\BasketResponse**](../Model/BasketResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getBasketAuthUrl()`

```php
getBasketAuthUrl($basket_ident, $return_url): \TebexHeadless\Model\BasketAuthResponseInner[]
```

Get auth links for basket

Fetches a basket's auth URL. The player should be directed here in order for them to authorize their account. When complete, they will be returned to the provided `returnUrl` and the basket will be authorized from that moment onwards.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$return_url = https://example.tebex.io/; // string | The URL you would like to redirect the user to after successful basket authentication.

try {
    $result = $apiInstance->getBasketAuthUrl($basket_ident, $return_url);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getBasketAuthUrl: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **return_url** | **string**| The URL you would like to redirect the user to after successful basket authentication. | |

### Return type

[**\TebexHeadless\Model\BasketAuthResponseInner[]**](../Model/BasketAuthResponseInner.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCategories()`

```php
getCategories(): \TebexHeadless\Model\CategoryResponse
```

Get all categories

Gets all categories from a webstore. This does not include package information. To include package information, add `?includePackages=1` to the URL.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getCategories();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCategories: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\CategoryResponse**](../Model/CategoryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCategoriesIncludePackages()`

```php
getCategoriesIncludePackages(): \TebexHeadless\Model\CategoryResponse
```

Gets all categories and packages

Gets all categories from a webstore including packages.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getCategoriesIncludePackages();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCategoriesIncludePackages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\CategoryResponse**](../Model/CategoryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCategory()`

```php
getCategory($category_id): \TebexHeadless\Model\SingleCategoryResponse
```

Get specific category

Gets information about a category and returns the packages in that category.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$category_id = 127244343; // string | The ID or slug of the category to fetch.

try {
    $result = $apiInstance->getCategory($category_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCategory: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **category_id** | **string**| The ID or slug of the category to fetch. | |

### Return type

[**\TebexHeadless\Model\SingleCategoryResponse**](../Model/SingleCategoryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCategoryIncludeDynamicPackages()`

```php
getCategoryIncludeDynamicPackages($category_id, $basket_ident): \TebexHeadless\Model\SingleCategoryResponse
```

Gets a specific category including packages, populating a dynamic category for the given basket.

Gets information about a category and returns the packages in that category. When the category is dynamic and `basketIdent` is provided, the category is populated with the packages associated with that basket.  If a basket identifier is not provided, a dynamic category will be empty as the basket is required to relate packages to the category.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$category_id = 1234; // string | The ID or slug of the category to fetch.
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.

try {
    $result = $apiInstance->getCategoryIncludeDynamicPackages($category_id, $basket_ident);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCategoryIncludeDynamicPackages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **category_id** | **string**| The ID or slug of the category to fetch. | |
| **basket_ident** | **string**| The basket identifier. | |

### Return type

[**\TebexHeadless\Model\SingleCategoryResponse**](../Model/SingleCategoryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCategoryIncludePackages()`

```php
getCategoryIncludePackages($category_id): \TebexHeadless\Model\SingleCategoryResponse
```

Get a category with all packages

Gets information about a category and returns the packages in that category.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$category_id = 127244343; // string | The ID or slug of the category to fetch.

try {
    $result = $apiInstance->getCategoryIncludePackages($category_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCategoryIncludePackages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **category_id** | **string**| The ID or slug of the category to fetch. | |

### Return type

[**\TebexHeadless\Model\SingleCategoryResponse**](../Model/SingleCategoryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCommunityGoal()`

```php
getCommunityGoal($community_goal_id): \TebexHeadless\Model\CommunityGoalResponse
```

Get a community goal.

Gets a single community goal by its ID.  Requires basic auth: the username is the webstore identifier and the password is the account's checkout API key.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$community_goal_id = 1; // int | The community goal ID.

try {
    $result = $apiInstance->getCommunityGoal($community_goal_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCommunityGoal: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **community_goal_id** | **int**| The community goal ID. | |

### Return type

[**\TebexHeadless\Model\CommunityGoalResponse**](../Model/CommunityGoalResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCommunityGoals()`

```php
getCommunityGoals($status): \TebexHeadless\Model\CommunityGoalsResponse
```

Get the webstore's community goals.

Lists the store's community goals. This does not depend on the sidebar's Community Goal module being configured.  Requires basic auth: the username is the webstore identifier and the password is the account's checkout API key.  If there are no matching goals, `data` is an empty array.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$status = array('status_example'); // string[] | Only return goals with these statuses, e.g. `status[]=active&status[]=completed`. A single `status=active` is also accepted. With no filter, all goals are returned.

try {
    $result = $apiInstance->getCommunityGoals($status);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCommunityGoals: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **status** | [**string[]**](../Model/string.md)| Only return goals with these statuses, e.g. &#x60;status[]&#x3D;active&amp;status[]&#x3D;completed&#x60;. A single &#x60;status&#x3D;active&#x60; is also accepted. With no filter, all goals are returned. | [optional] |

### Return type

[**\TebexHeadless\Model\CommunityGoalsResponse**](../Model/CommunityGoalsResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getCustomPages()`

```php
getCustomPages(): \TebexHeadless\Model\CMSPagesResponse
```

Get custom pages defined for the webstore.

Gets a list of custom pages associated with the webstore. These contain a `content` variable with the HTML content of the page.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getCustomPages();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getCustomPages: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\CMSPagesResponse**](../Model/CMSPagesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getDynamicCategories()`

```php
getDynamicCategories($basket_ident): \TebexHeadless\Model\CategoryResponse
```

Get Dynamic Categories

Gets all categories from a webstore including packages. When `basketIdent` is provided, dynamic categories are populated with the packages associated with that basket.  If a basket identifier is not provided, dynamic categories will be empty as the basket is required to relate packages to the category.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.

try {
    $result = $apiInstance->getDynamicCategories($basket_ident);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getDynamicCategories: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |

### Return type

[**\TebexHeadless\Model\CategoryResponse**](../Model/CategoryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getMilestoneProgram()`

```php
getMilestoneProgram(): \TebexHeadless\Model\MilestoneProgramResponse
```

Get the webstore's active Milestones program.

Milestones is the store's loyalty program: players earn points when they buy, and each points threshold they reach (a milestone) opens up rewards.  Returns the store's active program with every milestone and its rewards. No authentication is required, so it can be shown to visitors who have not logged in.  - Milestones are sorted by `point_threshold`, lowest first. - The earning fields and milestones are those of the configuration currently in effect. A change queued for the next period appears once that period starts. - Rewards whose package has been removed or disabled are left out. - If the store has no active program, this returns a 404.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getMilestoneProgram();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getMilestoneProgram: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\MilestoneProgramResponse**](../Model/MilestoneProgramResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getMilestoneProgress()`

```php
getMilestoneProgress($basket_ident): \TebexHeadless\Model\MilestoneProgressResponse
```

Get the basket player's Milestones progress.

Returns where the basket's player stands in the current period of the store's active Milestones program: their points, the milestone they hold, the next one, and every reward sorted into available, claimed or locked.  - The player is taken from the basket, so the basket needs a player first: authenticate it with `getBasketAuthUrl`, or create it with `username_id` using basic auth. Without one this returns a 401. - If the store has no active program, `data` is null. - All figures cover the current period and start again at the program's `next_period_start`. - A player with no purchases yet in the period is returned at 0 points. - Every reward in `program.milestones` appears in exactly one of `available_rewards`, `claimed_rewards` or `locked_rewards`:   - `locked_rewards`: the reward's milestone has not been reached.   - `claimed_rewards`: an `exclusive` reward the player has already bought this period (or holds in this basket), or a `free` or `discount` reward whose discounted purchase has been completed this period. `unlocked` rewards are never claimed.   - `available_rewards`: every other reward on a reached milestone.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.

try {
    $result = $apiInstance->getMilestoneProgress($basket_ident);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getMilestoneProgress: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |

### Return type

[**\TebexHeadless\Model\MilestoneProgressResponse**](../Model/MilestoneProgressResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPackage()`

```php
getPackage($package_id): \TebexHeadless\Model\SinglePackageResponse
```

Get package

Gets a package from a webstore by its `ident` or numeric ID.  - Using `ident` is recommended, since it works for every package type. Send it back exactly as returned; don't build or parse it. - `id` stays numeric for standard packages. For external packages `id` is synthetic, so always use `ident`.  Note: this endpoint does not support packages belonging to dynamic categories. Use the category endpoints with `includePackages=1` and `basketIdent` to fetch dynamic packages.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$package_id = 1272441812; // string | The package's `ident` (recommended, e.g. `pkg_12_456`) or numeric ID.

try {
    $result = $apiInstance->getPackage($package_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getPackage: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **package_id** | **string**| The package&#39;s &#x60;ident&#x60; (recommended, e.g. &#x60;pkg_12_456&#x60;) or numeric ID. | |

### Return type

[**\TebexHeadless\Model\SinglePackageResponse**](../Model/SinglePackageResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getPackagesForBasket()`

```php
getPackagesForBasket($basket_ident): \TebexHeadless\Model\PackageResponse
```

Get packages available for basket

Gets all packages available to the provided basket.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.

try {
    $result = $apiInstance->getPackagesForBasket($basket_ident);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getPackagesForBasket: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |

### Return type

[**\TebexHeadless\Model\PackageResponse**](../Model/PackageResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getRecentPayments()`

```php
getRecentPayments($limit): \TebexHeadless\Model\RecentPaymentsResponse
```

Get the webstore's recent payments.

Lists the store's most recent payments, newest first. This does not depend on the sidebar's Recent Payments module being configured.  Requires basic auth: the username is the webstore identifier and the password is the account's checkout API key.  - Free, manual, zero-price and incomplete payments are never included. - Responses are cached for 10 minutes. - If there are no payments, `data` is an empty array.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$limit = 5; // int | The number of payments to return, from 1 to 50.

try {
    $result = $apiInstance->getRecentPayments($limit);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getRecentPayments: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **limit** | **int**| The number of payments to return, from 1 to 50. | [optional] [default to 5] |

### Return type

[**\TebexHeadless\Model\RecentPaymentsResponse**](../Model/RecentPaymentsResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getSales()`

```php
getSales(): \TebexHeadless\Model\SalesResponse
```

Get the webstore's active sales.

Lists the store's currently active sales, in the same order as the control panel. No authentication is required.  - Only sales whose start/end window includes the current time are returned. Expired sales, future sales and Lighthouse sales are left out. - Hidden packages and categories (disabled, removed, unpublished, or inside a disabled category) are left out of every array. - If there are no active sales, `data` is an empty array.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getSales();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getSales: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\SalesResponse**](../Model/SalesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getSidebar()`

```php
getSidebar($token): \TebexHeadless\Model\ModulesResponse
```

Retrieves the available sidebar modules.

Retrieves the available sidebar modules configured for the store.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$token = some-uuid; // string | The webstore identifier.

try {
    $result = $apiInstance->getSidebar($token);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getSidebar: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **token** | **string**| The webstore identifier. | |

### Return type

[**\TebexHeadless\Model\ModulesResponse**](../Model/ModulesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getTopCustomer()`

```php
getTopCustomer($period): \TebexHeadless\Model\TopCustomerResponse
```

Get the webstore's top customer.

Gets the customer who spent the most in the given period. This does not depend on the sidebar's Top Customer module being configured.  Requires basic auth: the username is the webstore identifier and the password is the account's checkout API key.  - `total` is in the account's currency, net of tax, and matches the revenue statistics in the control panel. - Free, manual, zero-price and incomplete payments are never counted. - Responses are cached for 10 minutes. - If there is no top customer for the period, `data` is null.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$period = 'monthly'; // string | The period to rank customers over. `none` covers all time.

try {
    $result = $apiInstance->getTopCustomer($period);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getTopCustomer: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **period** | **string**| The period to rank customers over. &#x60;none&#x60; covers all time. | [optional] [default to &#39;monthly&#39;] |

### Return type

[**\TebexHeadless\Model\TopCustomerResponse**](../Model/TopCustomerResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getUserTieredCategories()`

```php
getUserTieredCategories($username_id): \TebexHeadless\Model\CategoryResponse
```

Get user's tiered categories

Gets all categories from the webstore, returning active tier information for the given player.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$username_id = 76561198042467022; // int

try {
    $result = $apiInstance->getUserTieredCategories($username_id);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getUserTieredCategories: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **username_id** | **int**|  | |

### Return type

[**\TebexHeadless\Model\CategoryResponse**](../Model/CategoryResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `getWebstore()`

```php
getWebstore(): \TebexHeadless\Model\WebstoreResponse
```

Get the webstore's information

Gets the webstore associated with the provided token

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);

try {
    $result = $apiInstance->getWebstore();
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->getWebstore: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**\TebexHeadless\Model\WebstoreResponse**](../Model/WebstoreResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `removeCoupon()`

```php
removeCoupon($basket_ident, $apply_coupon_request)
```

Remove a coupon from the basket.

Removes a coupon code from a basket

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$apply_coupon_request = new \TebexHeadless\Model\ApplyCouponRequest(); // \TebexHeadless\Model\ApplyCouponRequest | Provide a `coupon_code` to remove from the basket.

try {
    $apiInstance->removeCoupon($basket_ident, $apply_coupon_request);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->removeCoupon: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **apply_coupon_request** | [**\TebexHeadless\Model\ApplyCouponRequest**](../Model/ApplyCouponRequest.md)| Provide a &#x60;coupon_code&#x60; to remove from the basket. | [optional] |

### Return type

void (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `removeCreatorCode()`

```php
removeCreatorCode($basket_ident)
```

Removes the creator code from the basket.

Removes the creator code from the basket.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.

try {
    $apiInstance->removeCreatorCode($basket_ident);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->removeCreatorCode: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |

### Return type

void (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `removeGiftCard()`

```php
removeGiftCard($basket_ident, $remove_gift_card_request)
```

Remove a gift card from the basket.

Removes a gift card from the basket.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');



$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client()
);
$basket_ident = c00244-d2ac2e77418a55b25292a6bc7a719ad9c529ba2c; // string | The basket identifier.
$remove_gift_card_request = new \TebexHeadless\Model\RemoveGiftCardRequest(); // \TebexHeadless\Model\RemoveGiftCardRequest | Provide the `card_number` to remove from the basket.

try {
    $apiInstance->removeGiftCard($basket_ident, $remove_gift_card_request);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->removeGiftCard: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **basket_ident** | **string**| The basket identifier. | |
| **remove_gift_card_request** | [**\TebexHeadless\Model\RemoveGiftCardRequest**](../Model/RemoveGiftCardRequest.md)| Provide the &#x60;card_number&#x60; to remove from the basket. | [optional] |

### Return type

void (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)

## `updateTier()`

```php
updateTier($tier_id, $update_tier_request): \TebexHeadless\Model\UpdateTierResponse
```

Update user's tier to a new package

Updates a tier to a new package. A recurring payment updated webhook is sent when an update is successful.

### Example

```php
<?php
require_once(__DIR__ . '/vendor/autoload.php');


// Configure HTTP basic authorization: basicAuth
$config = TebexHeadless\Configuration::getDefaultConfiguration()
              ->setUsername('YOUR_USERNAME')
              ->setPassword('YOUR_PASSWORD');


$apiInstance = new TebexHeadless\Api\HeadlessApi(
    // If you want use custom http client, pass your client which implements `GuzzleHttp\ClientInterface`.
    // This is optional, `GuzzleHttp\Client` will be used as default.
    new GuzzleHttp\Client(),
    $config
);
$tier_id = 6276316; // int | The tier identifier
$update_tier_request = new \TebexHeadless\Model\UpdateTierRequest(); // \TebexHeadless\Model\UpdateTierRequest

try {
    $result = $apiInstance->updateTier($tier_id, $update_tier_request);
    print_r($result);
} catch (Exception $e) {
    echo 'Exception when calling HeadlessApi->updateTier: ', $e->getMessage(), PHP_EOL;
}
```

### Parameters

| Name | Type | Description  | Notes |
| ------------- | ------------- | ------------- | ------------- |
| **tier_id** | **int**| The tier identifier | |
| **update_tier_request** | [**\TebexHeadless\Model\UpdateTierRequest**](../Model/UpdateTierRequest.md)|  | [optional] |

### Return type

[**\TebexHeadless\Model\UpdateTierResponse**](../Model/UpdateTierResponse.md)

### Authorization

[basicAuth](../../README.md#basicAuth)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`

[[Back to top]](#) [[Back to API list]](../../README.md#endpoints)
[[Back to Model list]](../../README.md#models)
[[Back to README]](../../README.md)
