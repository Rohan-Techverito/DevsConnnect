package api

// Request/response shapes of the HTTP API. Field names and nullability follow
// the JSON that Prisma and the Express handlers produced.

type userDataJSON struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	CollegeName string `json:"collegeName"`
}

type contributionJSON struct {
	ID                  int    `json:"id"`
	RequesterID         int    `json:"requesterId"`
	PostID              int    `json:"postId"`
	Status              string `json:"status"`
	InterestDescription string `json:"interestDescription"`
	Rating              int    `json:"rating"`
	WishesToWorkOn      string `json:"wishesToWorkOn"`
	CreatedAt           jsTime `json:"created_at"`
	ChatRoomID          *int   `json:"chatRoomId"`
}

type requesterJSON struct {
	Name        string `json:"name"`
	CollegeName string `json:"collegeName"`
	Email       string `json:"email"`
}

// acceptedContributionJSON is the shape used inside getPost/:id.
type acceptedContributionJSON struct {
	contributionJSON
	Requester acceptedRequesterJSON `json:"requester"`
}

type acceptedRequesterJSON struct {
	Name        string `json:"name"`
	CollegeName string `json:"collegeName"`
}

type receivedContributionJSON struct {
	contributionJSON
	Requester     requesterJSON `json:"requester"`
	RequesterName string        `json:"requesterName"`
	CollegeName   string        `json:"collegeName"`
	PostName      string        `json:"postName"`
}

type myRequestPostJSON struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	User        string `json:"user"`
}

type myRequestJSON struct {
	ID                  int               `json:"id"`
	Status              string            `json:"status"`
	InterestDescription string            `json:"interestDescription"`
	WishesToWorkOn      string            `json:"wishesToWorkOn"`
	CreatedAt           jsTime            `json:"created_at"`
	Post                myRequestPostJSON `json:"post"`
}

type contributionStatusJSON struct {
	Status string `json:"status"`
}

type postJSON struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	UserID           int      `json:"userId"`
	GitHubLink       *string  `json:"gitHubLink"`
	DeployedLink     *string  `json:"deployedLink"`
	Likes            []string `json:"likes"`
	DemoVideoLink    *string  `json:"demoVideoLink"`
	ThumbnailImgURL  *string  `json:"thumbnailImgURL"`
	TechnologiesUsed []string `json:"technologiesUsed"`
	CreatedAt        jsTime   `json:"created_at"`
	User             string   `json:"user"`
}

// postWithRequests is used by getPosts?currentUserId=.
type postWithRequests struct {
	postJSON
	ContributionRequests []contributionStatusJSON `json:"contributionRequests"`
}

// postSearchJSON is used by getFilteredPosts?keyword=.
type postSearchJSON struct {
	postJSON
	ContributionRequests []contributionJSON `json:"contributionRequests"`
}

// postDetailJSON is used by getPost/:id.
type postDetailJSON struct {
	postJSON
	ContributionRequests []acceptedContributionJSON `json:"contributionRequests"`
	CollegeName          string                     `json:"collegeName"`
}

// collegePostJSON is used by getFilteredPosts?collegeName=.
type collegePostJSON struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	GitHubLink       *string  `json:"gitHubLink"`
	DeployedLink     *string  `json:"deployedLink"`
	DemoVideoLink    *string  `json:"demoVideoLink"`
	ThumbnailImgURL  *string  `json:"thumbnailImgURL"`
	TechnologiesUsed []string `json:"technologiesUsed"`
	CreatedAt        jsTime   `json:"created_at"`
	User             string   `json:"user"`
	Likes            []string `json:"likes"`
	CollegeName      string   `json:"collegeName"`
	NumLikes         int      `json:"numLikes"`
}

type chatRoomPostJSON struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	ThumbnailImgURL *string `json:"thumbnailImgURL"`
}

type chatUserJSON struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	CollegeName string `json:"collegeName"`
}

type chatMemberJSON struct {
	ID         int          `json:"id"`
	UserID     int          `json:"userId"`
	ChatRoomID int          `json:"chatRoomId"`
	JoinedAt   jsTime       `json:"joined_at"`
	User       chatUserJSON `json:"user"`
}

type chatRoomJSON struct {
	ID        int              `json:"id"`
	PostID    int              `json:"postId"`
	CreatedAt jsTime           `json:"created_at"`
	Post      chatRoomPostJSON `json:"post"`
	Members   []chatMemberJSON `json:"members"`
}

type messageJSON struct {
	ID         int    `json:"id"`
	ChatRoomID int    `json:"chatRoomId"`
	SenderID   int    `json:"senderId"`
	Content    string `json:"content"`
	SentAt     jsTime `json:"sent_at"`
}

type messageWithSenderJSON struct {
	messageJSON
	Sender chatUserJSON `json:"sender"`
}
