{
  fetchurl,
  fetchzip,
}: {
  # Immutable Chrome Web Store download URLs preserve the signed extension IDs.
  onepassword = fetchurl {
    name = "1password-8.12.51.2.crx";
    url = "https://clients2.googleusercontent.com/crx/blobs/AVFY1MPOqokGmrG51FKFmK4N6Nhl4AB8XsXwzlWhQ2zKlETijWudxWj290s4z05YMXwAX-eo11lR5XJbCWxba7nlcQOxO6QhSpa58EEV1pEHmkxFuTE7zflBpxjQSJwDrcSQAMZSmuXUtygio2xRWi7vAjAKAK7exRLK4g/AEBLFDKHHHDCDJPIFHHBDIOJPLFJNCOA_8_12_51_2.crx";
    sha256 = "eaa69890beb9dac632d0ed4273f41ae837d717d7f04c3593aef3c871bd2b1d12";
  };
  raindrop = fetchurl {
    name = "raindrop-6.8.7.crx";
    url = "https://clients2.googleusercontent.com/crx/blobs/AVFY1MPoVU2YbtpGi5L1GcsWzBhLVkq6Kg6U_5RqlzLFHfqhWuxEuZE4C-kvtywYzBnertgeoT0YfmIw9cDOjgxgw_c9H7ZnTtePZMIryVsjd-1Jw-PBcxzLJvsKHBdbuHoAxlKa5T4y-1RmBz4nMcU4_D9gEqveG3op/LDGFBFFKINOOELOADEKPMFOKLNOBPIEN_6_8_7_0.crx";
    sha256 = "c0a7136619f6a5d3d524dbb660efda8f3c614886d4e5c6cb94984f800cde68dc";
  };
  bitwarden = fetchurl {
    name = "bitwarden-2026.11.3.crx";
    url = "https://clients2.googleusercontent.com/crx/blobs/AVFY1MM66LR4WJIw-eF3wWrQhYTZGwvn-2J7hW4fyQkdHTUctYkqcCxLUwmkaOOYIV9f7OVME1i_VUJWfkv6DsrwwS5sMhPU1cLlfTCRHGIwl7En03wfR9sYjfBJAWggb0eUAMZSmuXCH4_Zv7iFv_Z2jMZLQQg2a9gACQ/NNGCECKBAPEBFIMNLNIIIAHKANDCLBLB_2026_11_3_0.crx";
    sha256 = "f6af04cee11d1f74a5dfbfd0b828ce9af21d26ee01390fd02240db1751002534";
  };
  # Full uBlock Origin is MV2; terminal-browser accepts it as an unpacked extension.
  ublock-origin = fetchzip {
    name = "ublock-origin-chromium-1.78.2";
    url = "https://github.com/gorhill/uBlock/releases/download/1.78.2/uBlock0_1.78.2.chromium.zip";
    hash = "sha256-fmC045bHycJRp4uR2yMqCC2763xPGsBWYfyQqSBe3TU=";
  };
}
