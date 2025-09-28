from django.db import models
from django.contrib.auth.models import User


# Create your models here.
##一对一进行关联的User表,用户信息 。

##用户信息
class Userinfo(models.Model):
    headImg = models.CharField(null=True, blank=True, max_length=200)
    nickName = models.CharField(null=True, blank=True, max_length=200)
    belong = models.OneToOneField(User, on_delete=models.CASCADE, null=True, blank=True)
    
    def get_user_info_name(self):
         if self.nickName:
             return self.nickName
         else:
             return self.belong.username
    def __int__(self):
        return self.id     


##栏目
class Lanmu(models.Model):
    name = models.CharField(null=True, blank=True, max_length=80)
    belong = models.ForeignKey('self', on_delete=models.SET_NULL, null=True, blank=True, related_name="lanmu_children")

    def __str__(self):
        return self.name
   

##文章  
class Article(models.Model):
    ##标题；
    title = models.CharField(null=True, blank=True, max_length=80)
    cover = models.CharField(null=True, blank=True, max_length=300)
    describe = models.CharField(null=True, blank=True, max_length=200)
    content = models.TextField()
    belong = models.ForeignKey(User, on_delete=models.CASCADE, null=True, blank=True, related_name='article_user')
    belong_lanmu = models.ForeignKey(Lanmu, on_delete=models.SET_NULL, null=True, blank=True,
                                     related_name='article_lanmu')
    is_delete = models.BooleanField(default=False, null=True, blank=True)
    view_count = models.IntegerField('浏览量',default=0, null=True, blank=True)
    add_time = models.DateTimeField('添加时间',auto_now_add=True, null=True, blank=True)
    delete_time = models.DateTimeField('删除时间',null=True, blank=True)
    delete_user = models.ForeignKey(User, on_delete=models.SET_NULL, null=True, blank=True, related_name='delete_user')
    class Meta:
        ordering = ['-id'] 
        verbose_name = '文章'
        verbose_name_plural = '文章列表'

    def __int__(self):
        return self.id


##文章分类
##评论
class Pinglun(models.Model):
    belong_user = models.ForeignKey(User, on_delete=models.CASCADE, null=True, blank=True, related_name='pinglun_user')
    belong = models.ForeignKey(Article, on_delete=models.CASCADE, null=True, blank=True, related_name='pinglun_article')
    text = models.CharField(null=True, blank=True, max_length=120)

    def __int__(self):
        return self.id


##收藏
class Favourite(models.Model):
    belong_user = models.ForeignKey(User, on_delete=models.CASCADE, null=True, blank=True, related_name='favor_user')
    belong = models.ForeignKey(Article, on_delete=models.CASCADE, null=True, blank=True, related_name='favor_article')

    def __int__(self):
        return self.id


##点赞
class Like(models.Model):
    belong_user = models.ForeignKey(User, on_delete=models.CASCADE, null=True, blank=True, related_name='like_user')
    belong = models.ForeignKey(Article, on_delete=models.CASCADE, null=True, blank=True, related_name='like_article')

    def __int__(self):
        return self.id


##打赏
class PayOrder(models.Model):
    order = models.CharField(null=True, blank=True, max_length=80),
    price = models.CharField(null=True, blank=True, max_length=80),
    status = models.BooleanField(default=False, null=True, blank=True)
    belong_user = models.ForeignKey(User, on_delete=models.CASCADE, null=True, blank=True, related_name='order_user')
    belong = models.ForeignKey(Article, on_delete=models.CASCADE, null=True, blank=True, related_name='order_article')

    def __int__(self):
        return self.id
        

class JobManage(models.Model):
    upload_time = models.DateTimeField(auto_now_add=True, null=True, blank=True)
    content = models.CharField("任务名称",null=True, blank=True, max_length=80)
    is_complete = models.BooleanField("是否完成",default=False, null=True, blank=True)
    user = models.ForeignKey(User, on_delete=models.CASCADE, null=True, blank=True, related_name='job_user')
    down_time = models.DateTimeField("结束时间",null=True, blank=True)

    def __int__(self):
        return self.id


