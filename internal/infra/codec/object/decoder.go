package object

import (
	"fmt"

	"buf.build/go/protovalidate"
	"github.com/google/uuid"

	metav1 "github.com/whicu/ai-canvas-helper/api/gen/go/canvas/meta/v1"
	objectv1 "github.com/whicu/ai-canvas-helper/api/gen/go/canvas/object/v1"
	shapev1 "github.com/whicu/ai-canvas-helper/api/gen/go/canvas/shape/v1"
	"github.com/whicu/ai-canvas-helper/internal/domain/meta"
	"github.com/whicu/ai-canvas-helper/internal/domain/object"
	"github.com/whicu/ai-canvas-helper/internal/domain/shape"
	"github.com/whicu/ai-canvas-helper/internal/domain/user"
	"google.golang.org/protobuf/proto"
)

type ObjectSerde struct {
	validator protovalidate.Validator
}

type ObjectsSerde struct {
	validator protovalidate.Validator
}

func NewObjectSerde() (*ObjectSerde, error) {
	v, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("init validator: %w", err)
	}
	return &ObjectSerde{validator: v}, nil
}

func NewObjectsSerde() (*ObjectsSerde, error) {
	v, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("init validator: %w", err)
	}
	return &ObjectsSerde{validator: v}, nil
}

func (s *ObjectSerde) Decode(data []byte) (*object.Object, error) {
	protoObj := &objectv1.Object{}
	if err := proto.Unmarshal(data, protoObj); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	if err := s.validator.Validate(protoObj); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}
	obj, err := protoToObject(protoObj)
	if err != nil {
		return nil, fmt.Errorf("convert: %w", err)
	}
	return obj, nil
}

func (s *ObjectSerde) Encode(obj *object.Object) ([]byte, error) {
	protoObj, err := objectToProto(obj)
	if err != nil {
		return nil, fmt.Errorf("convert: %w", err)
	}
	data, err := proto.Marshal(protoObj)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	return data, nil
}

func (s *ObjectsSerde) Decode(data []byte) (*object.Objects, error) {
	protoObjs := &objectv1.Objects{}
	if err := proto.Unmarshal(data, protoObjs); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	if err := s.validator.Validate(protoObjs); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}
	objs, err := protoToObjects(protoObjs)
	if err != nil {
		return nil, fmt.Errorf("convert: %w", err)
	}
	return objs, nil
}

func (s *ObjectsSerde) Encode(objs *object.Objects) ([]byte, error) {
	protoObjs, err := objectsToProto(objs)
	if err != nil {
		return nil, fmt.Errorf("convert: %w", err)
	}
	data, err := proto.Marshal(protoObjs)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	return data, nil
}

func protoToObjects(p *objectv1.Objects) (*object.Objects, error) {
	boardID, err := uuid.Parse(p.GetBoardId())
	if err != nil {
		return nil, fmt.Errorf("parse board_id: %w", err)
	}

	op, err := object.OperationFromString(p.GetOperation())
	if err != nil {
		return nil, fmt.Errorf("parse operation: %w", err)
	}

	items := make([]object.Object, 0, len(p.GetItems()))
	for i, protoItem := range p.GetItems() {
		obj, err := protoToObject(protoItem)
		if err != nil {
			return nil, fmt.Errorf("convert item[%d]: %w", i, err)
		}
		items = append(items, *obj)
	}

	return &object.Objects{
		BoardID:   meta.BoardID(boardID),
		Operation: op,
		Snapshot:  p.GetSnapshot(),
		Items:     items,
	}, nil
}

func objectsToProto(objs *object.Objects) (*objectv1.Objects, error) {
	items := make([]*objectv1.Object, 0, len(objs.Items))
	for i := range objs.Items {
		protoObj, err := objectToProto(&objs.Items[i])
		if err != nil {
			return nil, fmt.Errorf("convert item[%d]: %w", i, err)
		}
		items = append(items, protoObj)
	}

	return &objectv1.Objects{
		BoardId:   uuid.UUID(objs.BoardID).String(),
		Operation: objs.Operation.String(),
		Snapshot:  objs.Snapshot,
		Items:     items,
	}, nil
}

func protoToObject(p *objectv1.Object) (*object.Object, error) {
	m, err := protoToMeta(p.GetMeta())
	if err != nil {
		return nil, fmt.Errorf("map meta: %w", err)
	}

	objType, err := object.FromString(p.GetType())
	if err != nil {
		return nil, fmt.Errorf("parse type: %w", err)
	}

	return &object.Object{
		Meta:     m,
		Type:     objType,
		Position: protoToPoint(p.GetPosition()),
		Size:     protoToSize(p.GetSize()),
		ZIndex:   p.GetZIndex(),
		Locked:   p.GetLocked(),
		Content:  p.GetContent(),
	}, nil
}

func objectToProto(obj *object.Object) (*objectv1.Object, error) {
	return &objectv1.Object{
		Meta:     metaToProto(obj.Meta),
		Type:     obj.Type.String(),
		Position: pointToProto(obj.Position),
		Size:     sizeToProto(obj.Size),
		ZIndex:   obj.ZIndex,
		Locked:   obj.Locked,
		Content:  obj.Content,
	}, nil
}

// --- mapping: Meta ---

func protoToMeta(m *metav1.Meta) (meta.Meta, error) {
	id, err := uuid.Parse(m.GetId())
	if err != nil {
		return meta.Meta{}, fmt.Errorf("parse id: %w", err)
	}
	boardID, err := uuid.Parse(m.GetBoardId())
	if err != nil {
		return meta.Meta{}, fmt.Errorf("parse board_id: %w", err)
	}
	createdBy, err := uuid.Parse(m.GetCreatedBy())
	if err != nil {
		return meta.Meta{}, fmt.Errorf("parse created_by: %w", err)
	}
	updatedBy, err := uuid.Parse(m.GetUpdatedBy())
	if err != nil {
		return meta.Meta{}, fmt.Errorf("parse updated_by: %w", err)
	}
	return meta.Meta{
		ID:        meta.ObjectID(id),
		BoardID:   meta.BoardID(boardID),
		CreatedAt: m.GetCreatedAt(),
		UpdatedAt: m.GetUpdatedAt(),
		CreatedBy: user.UserID(createdBy),
		UpdatedBy: user.UserID(updatedBy),
	}, nil
}

func metaToProto(m meta.Meta) *metav1.Meta {
	return &metav1.Meta{
		Id:        uuid.UUID(m.ID).String(),
		BoardId:   uuid.UUID(m.BoardID).String(),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		CreatedBy: uuid.UUID(m.CreatedBy).String(),
		UpdatedBy: uuid.UUID(m.UpdatedBy).String(),
	}
}

// --- mapping: Shape ---

func protoToPoint(p *shapev1.Point) shape.Point {
	if p == nil {
		return shape.Point{}
	}
	return shape.Point{X: p.GetX(), Y: p.GetY()}
}

func pointToProto(p shape.Point) *shapev1.Point {
	return &shapev1.Point{X: p.X, Y: p.Y}
}

func protoToSize(s *shapev1.Size) shape.Size {
	if s == nil {
		return shape.Size{}
	}
	return shape.Size{Width: s.GetWidth(), Height: s.GetHeight()}
}

func sizeToProto(s shape.Size) *shapev1.Size {
	return &shapev1.Size{Width: s.Width, Height: s.Height}
}
