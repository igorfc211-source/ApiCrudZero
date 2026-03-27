package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)


type User struct{
  Name string `json:"name" binding:"required,min=1"`
  Age int  `json:"age" binding:"required,min=18"`
}

func main() {
	r := gin.Default()

  r.POST("/pingPost", func(c *gin.Context) {

    user := User{}

    err :=  c.ShouldBindJSON(&user)
    if err != nil{
      c.String(http.StatusBadRequest, err.Error())

    c.Abort()
    }

    c.JSON(http.StatusOK, user)
    
  })


  r.GET("/ping", func(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "message": "pong",
    })
    c.Next()
})


  r.GET("/ping/:id", func(c *gin.Context){

      c.JSON(200, gin.H{
        
        "message": c.Param("id"),
      
      })

  })



	r.Run(":8080")
}