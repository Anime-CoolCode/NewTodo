package controllers

import (
	"log"
	"todo/src/db"
	"todo/src/models"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func AddTodo(c fiber.Ctx) error {
	userId := c.Locals("userid")

	type messageBody struct {
		Title       string `json:"Title"`
		Description string `json:"Description"`
		Status      string `json:"Status"`
	}
	var message messageBody

	err := c.Bind().Body(&message)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"err": "cannot parse json",
		})
	}

	if message.Status != string(models.StatusCompleted) && message.Status != string(models.StatusIncomplete) {
		message.Status = string(models.StatusIncomplete)
	}

	todo := bson.M{
		"_id":         bson.NewObjectID(),
		"title":       message.Title,
		"description": message.Description,
		"status":      message.Status,
		"userId":      userId,
	}

	if _, err := db.DB.Collection("todos").InsertOne(c.Context(), todo); err != nil {
		return c.Status(fiber.ErrInternalServerError.Code).JSON(fiber.Map{
			"error": "could not create todo",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "todo successfully created",
		"todo":    todo,
	})
}

func GetTodos(c fiber.Ctx) error {
	userId := c.Locals("userid")

	//log.Println("user Id : ", userId)

	cursor, err := db.DB.Collection("todos").Find(c.Context(), bson.M{
		"userId": userId,
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not fetch todos",
		})
	}

	todos := []bson.M{}
	if err := cursor.All(c.Context(), &todos); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot parse Todos",
		})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"todo": todos,
	})

}

func DeleteTodo(c fiber.Ctx) error {
	userId := c.Locals("userid")
	todoId := c.Params("id")

	log.Println("User Id : ", userId, "\nTodoId : ", todoId)

	objId, err := bson.ObjectIDFromHex(todoId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "given id is not a vaild object id",
		})
	}

	filter := bson.M{
		"_id":    objId,
		"userId": userId,
	}

	result, err := db.DB.Collection("todos").DeleteOne(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.ErrInternalServerError.Code).JSON(fiber.Map{
			"error": "could not delete todo",
		})
	}

	if result.DeletedCount < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "could not find object",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "todo deleted successfully",
	})

}

func UpdateTodo(c fiber.Ctx) error {
	userId := c.Locals("userid")
	todoId := c.Params("id")

	log.Println("User Id : ", userId, "\nTodoId : ", todoId)

	type messageBody struct {
		Title       string `json:"Title"`
		Description string `json:"Description"`
		Status      string `json:"Status"`
	}
	var message messageBody

	objId, err := bson.ObjectIDFromHex(todoId)
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"error": "not a valid object id",
		})
	}

	if err := c.Bind().Body(&message); err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"error": "could not parse body",
		})
	}
	update := bson.M{}
	if message.Title != "" {
		update["title"] = message.Title
	}
	if message.Description != "" {
		update["description"] = message.Description
	}
	if message.Status != "" {
		update["status"] = message.Status
	}

	if len(update) < 1 {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"error": "nothing to update",
		})
	}

	filter := bson.M{
		"_id":    objId,
		"userId": userId,
	}

	result, err := db.DB.Collection("todos").UpdateOne(c.Context(), filter, bson.M{
		"$set": update,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot update todo",
		})
	}

	if result.MatchedCount == 0 {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"error": "cannot find todo",
		})
	}
	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "found todo but could not update it",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "todo updated successfully",
	})
}
