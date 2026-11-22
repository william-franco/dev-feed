using Xunit;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Text.Json.Serialization;

namespace DevFeedBackend.IntegrationTests;

public sealed class ApiE2ETests(CustomWebApplicationFactory factory) : IClassFixture<CustomWebApplicationFactory>
{
    private readonly HttpClient _client = factory.CreateClient();

    [Fact]
    public async Task OpenApi_register_login_and_posts_flow_succeeds()
    {
        var openapi = await _client.GetAsync("/openapi/v1.json");
        Assert.True(openapi.IsSuccessStatusCode);

        var email = $"user-{Guid.NewGuid():N}@test.local";
        var register = await _client.PostAsJsonAsync(
            "/api/v1/auth/register",
            new { name = "E2E User", email, password = "Pass123!" });
        Assert.True(register.IsSuccessStatusCode);

        var auth = await register.Content.ReadFromJsonAsync<AuthPayload>();
        Assert.NotNull(auth?.AccessToken);

        _client.DefaultRequestHeaders.Authorization = new AuthenticationHeaderValue("Bearer", auth.AccessToken);

        var listPosts = await _client.GetAsync("/api/v1/posts");
        Assert.True(listPosts.IsSuccessStatusCode);

        var createPost = await _client.PostAsJsonAsync(
            "/api/v1/posts",
            new { title = "E2E Post", content = "Hello", latitude = -23.5, longitude = -46.6 });
        Assert.True(createPost.IsSuccessStatusCode);
    }

    private sealed record AuthPayload(
        [property: JsonPropertyName("accessToken")] string AccessToken);
}