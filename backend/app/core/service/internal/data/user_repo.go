package data

import (
	"context"
	"errors"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/pagination"
	paginationFilter "github.com/tx7do/go-crud/pagination/filter"
	"github.com/tx7do/go-crud/viewer"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/sliceutil"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"
	"go-wind-cms/app/core/service/internal/data/ent/user"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"

	"go-wind-cms/pkg/constants"
)

type UserRepo interface {
	BeginTx(ctx context.Context) (tx *ent.Tx, err error)
	FinishTx(tx *ent.Tx, err error)
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error)

	Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error)

	Create(ctx context.Context, req *identityV1.CreateUserRequest) (*identityV1.User, error)
	CreateWithTx(ctx context.Context, tx *ent.Tx, data *identityV1.User) (*identityV1.User, error)

	Update(ctx context.Context, req *identityV1.UpdateUserRequest) error

	Delete(ctx context.Context, req *identityV1.DeleteUserRequest) error

	Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error)

	UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error)

	AssignUserRole(ctx context.Context, data *permissionV1.UserRole) error
	AssignUserRoles(ctx context.Context, userID int64, datas []*permissionV1.UserRole) error

	AssignUserOrgUnit(ctx context.Context, data *identityV1.UserOrgUnit) error
	AssignUserOrgUnits(ctx context.Context, userID int64, datas []*identityV1.UserOrgUnit) error

	AssignUserPosition(ctx context.Context, data *identityV1.UserPosition) error
	AssignUserPositions(ctx context.Context, userID int64, datas []*identityV1.UserPosition) error

	ListUsersByIds(ctx context.Context, ids []int64) ([]*identityV1.User, error)

	ListRoleIDsByUserID(ctx context.Context, userID int64) ([]int64, error)

	ListPositionIDsByUserID(ctx context.Context, userID int64) ([]int64, error)

	ListOrgUnitIDsByUserID(ctx context.Context, userID int64) ([]int64, error)
	ListUserRelationIDs(ctx context.Context, userID int64) (roleIDs []int64, positionIDs []int64, orgUnitIDs []int64, err error)

	ListUserIDsByOrgUnitIDs(ctx context.Context, orgUnitIDs []int64, excludeExpired bool) ([]int64, error)
	ListUserIDsByPositionIDs(ctx context.Context, positionIDs []int64, excludeExpired bool) ([]int64, error)
	ListUserIDsByRoleIDs(ctx context.Context, roleIDs []int64, excludeExpired bool) ([]int64, error)
}

type userRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[identityV1.User, ent.User]
	genderConverter *mapper.EnumTypeConverter[identityV1.User_Gender, user.Gender]
	statusConverter *mapper.EnumTypeConverter[identityV1.User_Status, user.Status]

	repository *entCrud.Repository[
		ent.UserQuery, ent.UserSelect,
		ent.UserCreate, ent.UserCreateBulk,
		ent.UserUpdate, ent.UserUpdateOne,
		ent.UserDelete,
		predicate.User,
		identityV1.User, ent.User,
	]

	userRoleRepo     *UserRoleRepo
	userOrgUnitRepo  *UserOrgUnitRepo
	userPositionRepo *UserPositionRepo

	membershipRepo *MembershipRepo
}

func NewUserRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	userRoleRepo *UserRoleRepo,
	userOrgUnitRepo *UserOrgUnitRepo,
	userPositionRepo *UserPositionRepo,
	membershipRepo *MembershipRepo,
) UserRepo {
	repo := &userRepo{
		log:              ctx.NewLoggerHelper("user/repo/core-service"),
		entClient:        entClient,
		mapper:           mapper.NewCopierMapper[identityV1.User, ent.User](),
		genderConverter:  mapper.NewEnumTypeConverter[identityV1.User_Gender, user.Gender](identityV1.User_Gender_name, identityV1.User_Gender_value),
		statusConverter:  mapper.NewEnumTypeConverter[identityV1.User_Status, user.Status](identityV1.User_Status_name, identityV1.User_Status_value),
		userRoleRepo:     userRoleRepo,
		userOrgUnitRepo:  userOrgUnitRepo,
		userPositionRepo: userPositionRepo,
		membershipRepo:   membershipRepo,
	}

	repo.init()

	return repo
}

func (r *userRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.UserQuery, ent.UserSelect,
		ent.UserCreate, ent.UserCreateBulk,
		ent.UserUpdate, ent.UserUpdateOne,
		ent.UserDelete,
		predicate.User,
		identityV1.User, ent.User,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.genderConverter.NewConverterPair())
	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
}

// Count 统计用户数量
func (r *userRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().User.Query()

	if req != nil {
		whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
		if err != nil {
			return 0, err
		}
		if len(whereSelectors) != 0 {
			builder.Modify(whereSelectors...)
		}
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, identityV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

// queryUserIDsByRelationIDs 根据关联关系查询用户ID列表
func (r *userRepo) queryUserIDsByRelationIDs(ctx context.Context, roleIDs []int64, orgUnitIDs []int64, positionIDs []int64) ([]int64, error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil, nil
	}

	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationOneToOne:
		return r.queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx, roleIDs, orgUnitIDs, positionIDs)
	case constants.UserTenantRelationOneToMany:
		return r.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, roleIDs, orgUnitIDs, positionIDs)
	}
}

// queryUserIDsByRelationIDsUserTenantRelationOneToMany 根据关联关系一对多查询用户ID列表
func (r *userRepo) queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx context.Context, roleIDs []int64, orgUnitIDs []int64, positionIDs []int64) ([]int64, error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil, nil
	}

	var err error

	var orgUnitUserIDs []int64
	var positionUserIDs []int64
	var roleUserIDs []int64

	if len(orgUnitIDs) > 0 {
		orgUnitUserIDs, err = r.membershipRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(positionIDs) > 0 {
		positionUserIDs, err = r.membershipRepo.ListUserIDsByPositionIDs(ctx, positionIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(roleIDs) > 0 {
		roleUserIDs, err = r.membershipRepo.ListUserIDsByRoleIDs(ctx, roleIDs, false)
		if err != nil {
			return nil, err
		}
	}

	// 收集所有非空列表用于求交集
	lists := make([][]int64, 0, 3)
	if orgUnitUserIDs != nil {
		lists = append(lists, orgUnitUserIDs)
	}
	if positionUserIDs != nil {
		lists = append(lists, positionUserIDs)
	}
	if roleUserIDs != nil {
		lists = append(lists, roleUserIDs)
	}

	// 如果没有任何实际列表（例如对应 ids 为空导致查询未执行），返回空
	if len(lists) == 0 {
		return []int64{}, nil
	}

	// 逐步求交集
	result := lists[0]
	for i := 1; i < len(lists); i++ {
		result = sliceutil.Intersection(result, lists[i])
		if len(result) == 0 {
			break
		}
	}

	return result, nil
}

// queryUserIDsByRelationIDsUserTenantRelationOneToOne 根据关联关系一对一查询用户ID列表
func (r *userRepo) queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx context.Context, roleIDs []int64, orgUnitIDs []int64, positionIDs []int64) ([]int64, error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil, nil
	}

	var err error

	var orgUnitUserIDs []int64
	var positionUserIDs []int64
	var roleUserIDs []int64
	if len(orgUnitIDs) > 0 {
		orgUnitUserIDs, err = r.userOrgUnitRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(positionIDs) > 0 {
		positionUserIDs, err = r.userPositionRepo.ListUserIDsByPositionIDs(ctx, positionIDs, false)
		if err != nil {
			return nil, err
		}
	}
	if len(roleIDs) > 0 {
		roleUserIDs, err = r.userRoleRepo.ListUserIDsByRoleIDs(ctx, roleIDs, false)
		if err != nil {
			return nil, err
		}
	}

	// 收集所有非空列表用于求交集
	lists := make([][]int64, 0, 3)
	if orgUnitUserIDs != nil {
		lists = append(lists, orgUnitUserIDs)
	}
	if positionUserIDs != nil {
		lists = append(lists, positionUserIDs)
	}
	if roleUserIDs != nil {
		lists = append(lists, roleUserIDs)
	}

	// 如果没有任何实际列表（例如对应 ids 为空导致查询未执行），返回空
	if len(lists) == 0 {
		return []int64{}, nil
	}

	// 逐步求交集
	result := lists[0]
	for i := 1; i < len(lists); i++ {
		result = sliceutil.Intersection(result, lists[i])
		if len(result) == 0 {
			break
		}
	}

	return result, nil
}

// List 列出用户
func (r *userRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().User.Query()

	filterExpr, err := paginationFilter.ConvertFilterByPagingRequest(req)
	if err != nil {
		r.log.Errorf("convert filter by paging request failed: %s", err.Error())
		return nil, err
	}

	excludeConditions := pagination.FilterFields(filterExpr, []string{
		"org_unit_id", "org_unit_ids",
		"position_id", "position_ids",
		"role_id", "role_ids",
	})

	var orgUnitIDs []int64
	var positionIDs []int64
	var roleIDs []int64
	for _, cond := range excludeConditions {
		//r.log.Debugf("excluding filter condition: field=%s operator=%s value=%v", cond.GetField(), cond.GetOp(), cond.GetValue())

		var val int64
		switch cond.GetField() {
		case "org_unit_id":
			if val, err = strconv.ParseInt(cond.GetValue(), 10, 64); err == nil {
				orgUnitIDs = append(orgUnitIDs, int64(val))
			} else {
				r.log.Errorf("parse org_unit_id value failed: %s", err.Error())
			}
		case "org_unit_ids":
			for _, v := range cond.GetValues() {
				if val, err = strconv.ParseInt(v, 10, 64); err == nil {
					orgUnitIDs = append(orgUnitIDs, int64(val))
				} else {
					r.log.Errorf("parse org_unit_ids value failed: %s", err.Error())
				}
			}

		case "position_id":
			if val, err = strconv.ParseInt(cond.GetValue(), 10, 64); err == nil {
				positionIDs = append(positionIDs, int64(val))
			} else {
				r.log.Errorf("parse position_id value failed: %s", err.Error())
			}
		case "position_ids":
			for _, v := range cond.GetValues() {
				if val, err = strconv.ParseInt(v, 10, 64); err == nil {
					positionIDs = append(positionIDs, int64(val))
				} else {
					r.log.Errorf("parse position_ids value failed: %s", err.Error())
				}
			}

		case "role_id":
			if val, err = strconv.ParseInt(cond.GetValue(), 10, 64); err == nil {
				roleIDs = append(roleIDs, int64(val))
			} else {
				r.log.Errorf("parse role_id value failed: %s", err.Error())
			}
		case "role_ids":
			for _, v := range cond.GetValues() {
				if val, err = strconv.ParseInt(v, 10, 64); err == nil {
					roleIDs = append(roleIDs, int64(val))
				} else {
					r.log.Errorf("parse role_ids value failed: %s", err.Error())
				}
			}
		}
	}

	var mergedUserIDs []int64
	mergedUserIDs, err = r.queryUserIDsByRelationIDs(ctx, roleIDs, orgUnitIDs, positionIDs)
	if err != nil {
		r.log.Errorf("query user ids by relation ids failed: %s", err.Error())
		return nil, err
	}

	//r.log.Debugf("filtered user ids by relation ids: [%v] [%v] [%v] [%v]", roleIDs, orgUnitIDs, positionIDs, mergedUserIDs)

	hasRelationFilter := len(roleIDs) > 0 || len(orgUnitIDs) > 0 || len(positionIDs) > 0
	if hasRelationFilter && len(mergedUserIDs) == 0 {
		// 如果有关系过滤条件但没有匹配的用户ID，直接返回空结果
		return &identityV1.ListUserResponse{Total: 0, Items: nil}, nil
	}

	if len(mergedUserIDs) > 0 {
		filterExpr.Conditions = append(filterExpr.Conditions, &paginationV1.FilterCondition{
			Field: "id",
			Op:    paginationV1.Operator_IN,
			Values: func() []string {
				values := make([]string, 0, len(mergedUserIDs))
				for _, id := range mergedUserIDs {
					values = append(values, strconv.FormatInt(int64(id), 10))
				}
				return values
			}(),
		})
	}

	req.FilteringType = &paginationV1.PagingRequest_FilterExpr{FilterExpr: filterExpr}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &identityV1.ListUserResponse{Total: 0, Items: nil}, nil
	}

	resp := &identityV1.ListUserResponse{
		Total: ret.Total,
		Items: ret.Items,
	}

	for _, item := range resp.Items {
		roleIDs, positionIDs, orgUnitIDs, err = r.ListUserRelationIDs(ctx, item.GetId())
		if err != nil {
			r.log.Errorf("list user relation ids failed: %s", err.Error())
			continue
		}
		item.RoleIds = roleIDs
		item.PositionIds = positionIDs
		item.OrgUnitIds = orgUnitIDs

		//r.log.Debugf("user id=%d role_ids=%v position_ids=%v org_unit_ids=%v", item.GetId(), roleIDs, positionIDs, orgUnitIDs)
	}

	return resp, nil
}

// Get 获取用户
func (r *userRepo) Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().User.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	case *identityV1.GetUserRequest_Id:
		whereCond = append(whereCond, user.IDEQ(req.GetId()))
	case *identityV1.GetUserRequest_Username:
		// username 仅在 (tenant_id, username) 维度唯一，平台上下文(tid=0)下按 username 查询
		// 会跨租户匹配多行导致 .Only() 报 not singular，且会泄露其他租户用户。
		// 仅允许在具名租户上下文(tid>0)下按 username 查询。
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, identityV1.ErrorBadRequest("tenant scope required to query user by username")
		}
		whereCond = append(whereCond, user.UsernameEQ(req.GetUsername()))
	default:
		whereCond = append(whereCond, user.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	roleIDs, positionIDs, orgUnitIDs, err := r.ListUserRelationIDs(ctx, dto.GetId())
	if err != nil {
		r.log.Errorf("list user relation ids failed: %s", err.Error())
	}
	dto.RoleIds = roleIDs
	dto.PositionIds = positionIDs
	dto.OrgUnitIds = orgUnitIDs

	r.log.Debugf("get user id=%d role_ids=%v position_ids=%v org_unit_ids=%v", dto.GetId(), roleIDs, positionIDs, orgUnitIDs)

	return dto, err
}

// Create 创建用户
func (r *userRepo) Create(ctx context.Context, req *identityV1.CreateUserRequest) (dto *identityV1.User, err error) {
	if req == nil || req.Data == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.CreateWithTx(ctx, tx, req.GetData())
}

// CreateWithTx 在事务中创建用户
func (r *userRepo) CreateWithTx(ctx context.Context, tx *ent.Tx, data *identityV1.User) (dto *identityV1.User, err error) {
	if data == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := tx.User.Create().
		SetNillableTenantID(data.TenantId).
		SetNillableUsername(data.Username).
		SetNillableNickname(data.Nickname).
		SetNillableRealname(data.Realname).
		SetNillableAvatar(data.Avatar).
		SetNillableEmail(data.Email).
		SetNillableMobile(data.Mobile).
		SetNillableTelephone(data.Telephone).
		SetNillableRegion(data.Region).
		SetNillableAddress(data.Address).
		SetNillableLocale(data.Locale).
		SetNillableDescription(data.Description).
		SetNillableRemark(data.Remark).
		SetNillableLastLoginAt(timeutil.TimestamppbToTime(data.LastLoginAt)).
		SetNillableLockedUntil(timeutil.TimestamppbToTime(data.LockedUntil)).
		SetNillableLastLoginIP(data.LastLoginIp).
		SetNillableGender(r.genderConverter.ToEntity(data.Gender)).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Id != nil {
		builder.SetID(data.GetId())
	}

	var entity *ent.User
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert user failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("insert user failed")
	}

	if data.GetRoleId() > 0 {
		data.RoleIds = append(data.RoleIds, data.GetRoleId())
	}
	if data.GetOrgUnitId() > 0 {
		data.OrgUnitIds = append(data.OrgUnitIds, data.GetOrgUnitId())
	}
	if data.GetPositionId() > 0 {
		data.PositionIds = append(data.PositionIds, data.GetPositionId())
	}

	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		if err = r.assignUserRelations(ctx, tx,
			data.GetTenantId(), entity.ID,
			data.GetRoleIds(),
			data.GetOrgUnitIds(),
			data.GetPositionIds()); err != nil {
			return nil, err
		}
	case constants.UserTenantRelationOneToMany:
		if err = r.assignMembershipRelations(ctx, tx,
			data.GetTenantId(), entity.ID,
			data.GetRoleIds(),
			data.GetOrgUnitIds(),
			data.GetPositionIds()); err != nil {
			return nil, err
		}
	}

	return r.mapper.ToDTO(entity), nil
}

// BeginTx 启动一个数据库事务，返回事务对象。
// 调用方必须使用命名返回值 err，并在 defer 中调用 FinishTx(tx, err)。
// FinishTx 根据调用方的 err 决定回滚或提交——此时 err 反映的是
// 调用函数的最终错误状态，而非 BeginTx 自身的 err。
func (r *userRepo) BeginTx(ctx context.Context) (tx *ent.Tx, err error) {
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("start transaction failed")
	}
	return tx, nil
}

// FinishTx 根据 err 是否为 nil 决定回滚或提交事务。
// err 必须是调用方函数的命名返回值，由 defer 传递——这样 Go 的延迟求值
// 会在函数返回时读取 err 的最终值。
func (r *userRepo) FinishTx(tx *ent.Tx, err error) {
	if tx == nil {
		return
	}
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
		}
		return
	}
	if commitErr := tx.Commit(); commitErr != nil {
		r.log.Errorf("transaction commit failed: %s", commitErr.Error())
	}
}

// Update 更新用户
func (r *userRepo) Update(ctx context.Context, req *identityV1.UpdateUserRequest) (err error) {
	if req == nil || req.Data == nil {
		return identityV1.ErrorBadRequest("invalid parameter")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		var existResp *identityV1.UserExistsResponse
		existResp, err = r.UserExists(ctx, &identityV1.UserExistsRequest{
			QueryBy: &identityV1.UserExistsRequest_Id{Id: req.GetData().GetId()},
		})
		if err != nil {
			return err
		}
		if !existResp.Exist {
			createReq := &identityV1.CreateUserRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			_, err = r.Create(ctx, createReq)
			return err
		}
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	var roleIds []int64
	if len(req.Data.GetRoleIds()) > 0 {
		roleIds = req.Data.GetRoleIds()
	}
	if req.Data.RoleId != nil && *req.Data.RoleId > 0 {
		roleIds = append(roleIds, *req.Data.RoleId)
	}
	roleIds = sliceutil.Unique(roleIds)

	var orgUnitIds []int64
	if len(req.Data.GetOrgUnitIds()) > 0 {
		orgUnitIds = req.Data.GetOrgUnitIds()
	}
	if req.Data.OrgUnitId != nil && *req.Data.OrgUnitId > 0 {
		orgUnitIds = append(orgUnitIds, *req.Data.OrgUnitId)
	}
	orgUnitIds = sliceutil.Unique(orgUnitIds)

	var positionIds []int64
	if len(req.Data.GetPositionIds()) > 0 {
		positionIds = req.Data.GetPositionIds()
	}
	if req.Data.PositionId != nil && *req.Data.PositionId > 0 {
		positionIds = append(positionIds, *req.Data.PositionId)
	}
	positionIds = sliceutil.Unique(positionIds)

	if req.UpdateMask != nil {
		req.UpdateMask.Paths = sliceutil.FilterBlacklist(req.UpdateMask.Paths, []string{
			"role_ids",
			"position_ids",
			"org_unit_ids",
			// 鉴权/会话/锁止状态为服务端管理字段，不可由客户端经 Update 设置
			"last_login_at",
			"last_login_ip",
			"locked_until",
			"status",
		})
	}

	var entity *identityV1.User
	builder := tx.User.UpdateOneID(req.GetId())
	// 租户作用域：仅更新本租户用户，避免跨租户改他人账号
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(user.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	entity, err = r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *identityV1.User) {
			builder.
				SetNillableNickname(req.Data.Nickname).
				SetNillableRealname(req.Data.Realname).
				SetNillableAvatar(req.Data.Avatar).
				SetNillableEmail(req.Data.Email).
				SetNillableMobile(req.Data.Mobile).
				SetNillableTelephone(req.Data.Telephone).
				SetNillableRegion(req.Data.Region).
				SetNillableAddress(req.Data.Address).
				SetNillableLocale(req.Data.Locale).
				SetNillableDescription(req.Data.Description).
				SetNillableRemark(req.Data.Remark).
				SetNillableGender(r.genderConverter.ToEntity(req.Data.Gender)).
				SetUpdatedAt(time.Now())
			// updated_by 强制取调用者身份，保证审计归属真实，忽略客户端值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(user.FieldID, req.GetId()))
		},
	)
	if err != nil {
		return err
	}

	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		if err = r.assignUserRelations(ctx, tx,
			entity.GetTenantId(),
			req.GetId(),
			roleIds,
			orgUnitIds,
			positionIds); err != nil {
			return err
		}
	case constants.UserTenantRelationOneToMany:
		if err = r.assignMembershipRelations(ctx, tx,
			entity.GetTenantId(),
			req.GetId(),
			roleIds,
			orgUnitIds,
			positionIds); err != nil {
			return err
		}
	}

	return err
}

// Delete 删除用户
func (r *userRepo) Delete(ctx context.Context, req *identityV1.DeleteUserRequest) (err error) {
	if req == nil {
		return identityV1.ErrorBadRequest("invalid parameter")
	}
	var existResp *identityV1.UserExistsResponse
	existReq := &identityV1.UserExistsRequest{}
	switch req.QueryBy.(type) {
	default:
	case *identityV1.DeleteUserRequest_Id:
		existReq.QueryBy = &identityV1.UserExistsRequest_Id{Id: req.GetId()}
	case *identityV1.DeleteUserRequest_Username:
		existReq.QueryBy = &identityV1.UserExistsRequest_Username{Username: req.GetUsername()}
	}
	existResp, err = r.UserExists(ctx, existReq)
	if err != nil {
		return err
	}
	if !existResp.Exist {
		return identityV1.ErrorNotFound("user not found")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	builder := tx.User.Delete()

	switch req.QueryBy.(type) {
	case *identityV1.DeleteUserRequest_Id:
		builder.Where(user.IDEQ(req.GetId()))
		// 租户作用域：仅删除本租户用户，避免跨租户删他人账号
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			builder.Where(user.TenantIDEQ(tid))
		}
	case *identityV1.DeleteUserRequest_Username:
		// username 仅在 (tenant_id, username) 维度唯一，平台上下文(tid=0)下按 username 删除
		// 会误删所有租户的同名用户。仅允许在具名租户上下文(tid>0)下按 username 删除。
		// (Delete 不经 Querier interceptor，必须显式加租户过滤)
		tid, hasTenant := maybeTenantFromViewer(ctx)
		if !hasTenant {
			return identityV1.ErrorBadRequest("tenant scope required to delete user by username")
		}
		builder.Where(user.UsernameEQ(req.GetUsername()), user.TenantIDEQ(tid))
	default:
		builder.Where(user.IDEQ(req.GetId()))
		// 租户作用域：仅删除本租户用户，避免跨租户删他人账号
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			builder.Where(user.TenantIDEQ(tid))
		}
	}

	if _, err = builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return identityV1.ErrorNotFound("user not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return identityV1.ErrorInternalServerError("delete failed")
	}

	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		if err = r.removeUserRelations(ctx, tx, req.GetId()); err != nil {
			return err
		}
	case constants.UserTenantRelationOneToMany:
		if err = r.removeMembershipRelations(ctx, tx, req.GetId()); err != nil {
			return err
		}
	}

	return nil
}

// removeUserRelations 移除用户关联关系
func (r *userRepo) removeUserRelations(ctx context.Context, tx *ent.Tx, userID int64) error {
	var errs []error
	if err := r.userRoleRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user role relations failed: %s", err.Error())
		errs = append(errs, err)
	}
	if err := r.userOrgUnitRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user org unit relations failed: %s", err.Error())
		errs = append(errs, err)
	}
	if err := r.userPositionRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user position relations failed: %s", err.Error())
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// removeMembershipRelations 移除用户关联关系（通过 Membership 关联）
func (r *userRepo) removeMembershipRelations(ctx context.Context, tx *ent.Tx, userID int64) error {
	if err := r.membershipRepo.CleanRelationsByUserID(ctx, tx, userID); err != nil {
		r.log.Errorf("clean user membership relations failed: %s", err.Error())
		return err
	}
	return nil
}

// UserExists 检查用户是否存在
func (r *userRepo) UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error) {
	builder := r.entClient.Client().User.Query()

	switch req.QueryBy.(type) {
	case *identityV1.UserExistsRequest_Id:
		builder.Where(user.IDEQ(req.GetId()))
	case *identityV1.UserExistsRequest_Username:
		// username 仅在 (tenant_id, username) 维度唯一：
		// - 具名租户上下文(tid>0)：限定本租户内查询；
		// - 平台管理员(tid=0)：跨租户全局查询——创建新租户时没有租户上下文可用，
		//   需要校验管理员用户名全局占用情况；平台管理员本身受信，无探测泄露问题；
		// - 未认证上下文：拒绝，防止匿名探测。
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			builder.Where(user.TenantIDEQ(tid))
		} else if _, authed := viewer.FromContext(ctx); !authed {
			return &identityV1.UserExistsResponse{Exist: false}, identityV1.ErrorBadRequest("tenant scope required to check user exists by username")
		}
		builder.Where(user.UsernameEQ(req.GetUsername()))
	default:
		return &identityV1.UserExistsResponse{
			Exist: false,
		}, identityV1.ErrorBadRequest("invalid query by type")
	}

	exist, err := builder.Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return &identityV1.UserExistsResponse{
			Exist: false,
		}, identityV1.ErrorInternalServerError("query exist failed")
	}

	return &identityV1.UserExistsResponse{
		Exist: exist,
	}, nil
}

// assignMembershipRelations 分配用户关联关系（通过 Membership 关联）
func (r *userRepo) assignMembershipRelations(ctx context.Context, tx *ent.Tx,
	tenantID, userID int64,
	roleIDs, orgUnitIDs, positionIDs []int64,
) error {
	now := time.Now()
	err := r.membershipRepo.AssignTenantMembershipWithTx(ctx, tx, &identityV1.Membership{
		TenantId:   trans.Ptr(tenantID),
		UserId:     trans.Ptr(userID),
		Status:     identityV1.Membership_ACTIVE.Enum(),
		IsPrimary:  trans.Ptr(true),
		AssignedAt: timeutil.TimeToTimestamppb(&now),

		RoleIds:     roleIDs,
		OrgUnitIds:  orgUnitIDs,
		PositionIds: positionIDs,
	})
	if err != nil {
		return err
	}

	return nil
}

// assignUserRelations 分配用户关联关系
func (r *userRepo) assignUserRelations(ctx context.Context, tx *ent.Tx,
	tenantID, userID int64,
	roleIDs, orgUnitIDs, positionIDs []int64,
) (err error) {
	if len(roleIDs) == 0 && len(orgUnitIDs) == 0 && len(positionIDs) == 0 {
		return nil
	}

	now := time.Now()

	if len(roleIDs) > 0 {
		roleIDs = sliceutil.Unique(roleIDs)
		var userRoles []*permissionV1.UserRole
		for _, roleID := range roleIDs {
			userRoles = append(userRoles, &permissionV1.UserRole{
				TenantId:   trans.Ptr(tenantID),
				UserId:     trans.Ptr(userID),
				RoleId:     trans.Ptr(roleID),
				Status:     permissionV1.UserRole_ACTIVE.Enum(),
				IsPrimary:  trans.Ptr(true),
				AssignedAt: timeutil.TimeToTimestamppb(&now),
			})
		}
		if err = r.userRoleRepo.AssignUserRoles(ctx, tx, userID, userRoles); err != nil {
			return err
		}
	}
	if len(orgUnitIDs) > 0 {
		orgUnitIDs = sliceutil.Unique(orgUnitIDs)
		//r.log.Debugf("assigning org unit ids: %v", orgUnitIDs)
		var userOrgUnits []*identityV1.UserOrgUnit
		for _, orgUnitID := range orgUnitIDs {
			userOrgUnits = append(userOrgUnits, &identityV1.UserOrgUnit{
				TenantId:   trans.Ptr(tenantID),
				UserId:     trans.Ptr(userID),
				OrgUnitId:  trans.Ptr(orgUnitID),
				Status:     identityV1.UserOrgUnit_ACTIVE.Enum(),
				IsPrimary:  trans.Ptr(true),
				AssignedAt: timeutil.TimeToTimestamppb(&now),
			})
		}
		if err = r.userOrgUnitRepo.AssignUserOrgUnits(ctx, tx, userID, userOrgUnits); err != nil {
			return err
		}
	}
	if len(positionIDs) > 0 {
		positionIDs = sliceutil.Unique(positionIDs)
		//r.log.Debugf("assigning position ids: %v", positionIDs)
		var userPositions []*identityV1.UserPosition
		for _, positionID := range positionIDs {
			userPositions = append(userPositions, &identityV1.UserPosition{
				TenantId:   trans.Ptr(tenantID),
				UserId:     trans.Ptr(userID),
				PositionId: trans.Ptr(positionID),
				Status:     identityV1.UserPosition_ACTIVE.Enum(),
				IsPrimary:  trans.Ptr(true),
				AssignedAt: timeutil.TimeToTimestamppb(&now),
			})
		}
		if err = r.userPositionRepo.AssignUserPositions(ctx, tx, userID, userPositions); err != nil {
			return err
		}
	}

	return nil
}

// AssignUserRole 分配角色
func (r *userRepo) AssignUserRole(ctx context.Context, data *permissionV1.UserRole) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userRoleRepo.AssignUserRole(ctx, tx, data)
}

// AssignUserRoles 分配角色
func (r *userRepo) AssignUserRoles(ctx context.Context, userID int64, datas []*permissionV1.UserRole) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userRoleRepo.AssignUserRoles(ctx, tx, userID, datas)
}

// AssignUserOrgUnit 分配组织单元给用户
func (r *userRepo) AssignUserOrgUnit(ctx context.Context, data *identityV1.UserOrgUnit) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userOrgUnitRepo.AssignUserOrgUnit(ctx, tx, data)
}

// AssignUserOrgUnits 分配组织单元给用户
func (r *userRepo) AssignUserOrgUnits(ctx context.Context, userID int64, datas []*identityV1.UserOrgUnit) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userOrgUnitRepo.AssignUserOrgUnits(ctx, tx, userID, datas)
}

// AssignUserPosition 分配岗位给用户
func (r *userRepo) AssignUserPosition(ctx context.Context, data *identityV1.UserPosition) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userPositionRepo.AssignUserPosition(ctx, tx, data)
}

// AssignUserPositions 分配岗位给用户
func (r *userRepo) AssignUserPositions(ctx context.Context, userID int64, datas []*identityV1.UserPosition) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	return r.userPositionRepo.AssignUserPositions(ctx, tx, userID, datas)
}

// ListUsersByIds 根据ID列表获取用户列表
func (r *userRepo) ListUsersByIds(ctx context.Context, ids []int64) ([]*identityV1.User, error) {
	if len(ids) == 0 {
		return []*identityV1.User{}, nil
	}

	entities, err := r.entClient.Client().User.Query().
		Where(user.IDIn(ids...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query user by ids failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query user by ids failed")
	}

	dtos := make([]*identityV1.User, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

func (r *userRepo) ListRoleIDsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		return r.userRoleRepo.ListRoleIDs(ctx, userID, false)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListMembershipRoleIDs(ctx, userID)
	}
}

func (r *userRepo) ListPositionIDsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		return r.userPositionRepo.ListPositionIDs(ctx, userID, false)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListMembershipPositionIDs(ctx, userID)
	}
}

func (r *userRepo) ListOrgUnitIDsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		return r.userOrgUnitRepo.ListOrgUnitIDs(ctx, userID, false)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListMembershipOrgUnitIDs(ctx, userID)
	}
}

// ListUserRelationIDs 列出用户关联的角色、岗位、组织单元ID列表
func (r *userRepo) ListUserRelationIDs(ctx context.Context, userID int64) (roleIDs []int64, positionIDs []int64, orgUnitIDs []int64, err error) {
	if userID == 0 {
		return
	}

	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationOneToOne:
		return r.listUserRelationIDs(ctx, userID)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListMembershipRelationIDs(ctx, userID)
	}
}

// listUserRelationIDsOneToOne 列出用户关联的角色、岗位、组织单元ID列表（一对一关系）
func (r *userRepo) listUserRelationIDs(ctx context.Context, userID int64) (roleIDs []int64, positionIDs []int64, orgUnitIDs []int64, err error) {
	if userID == 0 {
		r.log.Errorf("invalid user id: %d", userID)
		return
	}

	if roleIDs, err = r.userRoleRepo.ListRoleIDs(ctx, userID, false); err != nil {
		r.log.Errorf("list user role ids failed: %s", err.Error())
		return
	}

	if positionIDs, err = r.userPositionRepo.ListPositionIDs(ctx, userID, false); err != nil {
		r.log.Errorf("list user position ids failed: %s", err.Error())
		return
	}

	if orgUnitIDs, err = r.userOrgUnitRepo.ListOrgUnitIDs(ctx, userID, false); err != nil {
		r.log.Errorf("list user org unit ids failed: %s", err.Error())
		return
	}

	r.log.Debugf("list user relation ids: user_id=%d role_ids=%v position_ids=%v org_unit_ids=%v", userID, roleIDs, positionIDs, orgUnitIDs)

	return
}

func (r *userRepo) ListUserIDsByOrgUnitIDs(ctx context.Context, orgUnitIDs []int64, excludeExpired bool) ([]int64, error) {
	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		return r.userOrgUnitRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, excludeExpired)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListUserIDsByOrgUnitIDs(ctx, orgUnitIDs, excludeExpired)
	}
}

func (r *userRepo) ListUserIDsByPositionIDs(ctx context.Context, positionIDs []int64, excludeExpired bool) ([]int64, error) {
	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		return r.userPositionRepo.ListUserIDsByPositionIDs(ctx, positionIDs, excludeExpired)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListUserIDsByPositionIDs(ctx, positionIDs, excludeExpired)
	}
}

func (r *userRepo) ListUserIDsByRoleIDs(ctx context.Context, roleIDs []int64, excludeExpired bool) ([]int64, error) {
	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationNone, constants.UserTenantRelationOneToOne:
		return r.userRoleRepo.ListUserIDsByRoleIDs(ctx, roleIDs, excludeExpired)
	case constants.UserTenantRelationOneToMany:
		return r.membershipRepo.ListUserIDsByRoleIDs(ctx, roleIDs, excludeExpired)
	}
}
