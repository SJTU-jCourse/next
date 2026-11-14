import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { brand } from "@/config/brand"

export function FaqPage() {
  return (
    <>
      <PageTitle>常见问题</PageTitle>
      <PageShell>
        <div className="space-y-6">
          <PageHeader
            title="常见问题"
            description="关于点评撰写、社区内容、隐私和联系方式的说明"
          />

          <div className="divide-y rounded-lg border">
            <section className="space-y-3 p-4">
              <h2 className="text-item-title">我该点评哪些课程？写什么？</h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  所有的课程。但如果你想帮忙，最好的是那些还没有点评的课程和老师。请不要吝啬你的好评，也不要害怕说坏话。
                </p>
                <p>
                  即使是没有什么亮点的课程也值得你来写一条点评，因为“这门课很正常”也是很重要的信息。寥寥几字可以拯救无数人的迷茫。
                </p>
                <p>
                  社区鼓励大家在写点评的时候各显神通，当然一个理想的点评应该：
                </p>
                <ul className="list-disc space-y-1 pl-5">
                  <li>
                    饱含事实。“某课很无聊”不是个好的点评，“某课的老师只会读PPT”还可以。你应该只点评自己上过的课程，而不是道听途说的评价。我们鼓励列举事实，不鼓励情绪宣泄。
                  </li>
                  <li>
                    全面。课堂、考核、课下，以及特别的体验。这些维度和故事都涉及会很棒。
                  </li>
                  <li>
                    清晰。点评不应滥用缩写、绰号、梗，或者对缺乏背景的读者难以理解的其他用语或者描述方式。
                  </li>
                </ul>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">
                选课社区是用来找到“水课”的吗？这是否会伤害教学质量？
              </h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  这不是社区的主题。我们希望的是提供完全信息，方便同学们了解这门课的风格、考核标准与历史，而不是哪些课容易满绩。
                </p>
                <p>
                  我们相信来自广大同学的监督和信息交换可以带来更大的教学质量提升。这就是为什么我们弱化
                  1-5 星的“推荐”“不推荐”评分，而是主张文字内容。
                </p>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">
                我喜欢看 1-5 星评分的数据，不喜欢看字。
              </h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  数据本身是个伪命题。每个同学对于一门课是否推荐、工作量是否大的判断标准不一样，用数字衡量看似很客观，实际上主观得很。
                </p>
                <p>
                  文字可以透露实质的信息，比如某门课大作业是帮着老师实验室做项目，但是给分极好。按
                  1-5 评分，可能这门课能登水课榜首，但这也会坑很多人。
                </p>
                <p>
                  当然数据会让信息更好索引和浏览，因此在统计上合理的条件下，我们会提供一些统计数据。我们在努力达到平衡。
                </p>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">
                请特别注意，“数据”会给人错误的信心
              </h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  我们通常喜欢相信数字。但请注意，社区上的数字是完全人造的。点评中填写的成绩是自由填写的，从而不一定真实、准确或者有任何参考意义。
                </p>
                <p>
                  课程评价的分数就更加主观了。我们再次着重强调，数据会骗人，内容才是这个网站存在的核心。
                </p>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">选课社区由谁来管理？</h2>
              <p className="text-body leading-7 text-muted-foreground">
                上海交通大学在校（或/与曾经在校）生，包括创始者和一些其他合作人。我们会确保此站的管理员中至少有一人为目前的在校生。
              </p>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">
                我会因为在这里发表点评而被约谈吗？
              </h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  尽管我们使用 jAccount
                  注册和登录（用于避免刷赞），但数据库里只存放了其哈希值。
                </p>
                <p>
                  如果有人找到我们，我们也无法把你交出来，因为我们不知道你是谁，除非你自己在点评里自报家门。
                </p>
                <p>
                  当然我们希望在匿名保护下你的点评依然是真实而客观的。请不要吝啬你的评价，无论是批评还是赞扬。
                </p>
                <p>
                  当然我们相信开明的上海交通大学行政机构和教职工不会因为对本科生课程的评价就试图约谈学生。
                </p>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">网站上的内容是否受管理？</h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  秉承着完全信息原则，我们不修改网站上的课程点评，也不评价内容的真实性。
                </p>
                <p>
                  这不意味着我们完全不管理社区内容。以下内容本社区不予接受：
                </p>
                <ul className="list-disc space-y-1 pl-5">
                  <li>非课程点评信息。例如广告、对社区的攻击等。</li>
                  <li>
                    刷点评。在多门课程中发表相似而无帮助的内容，特别在我们认定用户未真实上过这些课的情况下。
                  </li>
                  <li>
                    侵害他人利益。例如暴露没有必要的个人隐私、与课程内容无关的诽谤和人身攻击等。
                  </li>
                  <li>违反用户所在地区法律的其他内容。</li>
                </ul>
                <p>
                  社区管理员将删除此类内容，并视情况在一段时间内禁止该用户使用选课社区。
                </p>
                <p>
                  原则上我们不修改内容，只修正事实性错误和重新排版，如修改错误的课程、学期、成绩格式，删去无内容的占位符等。
                </p>
                <p>
                  社区管理员可能会对存在不确定真实内容的点评做出标注，以提醒用户注意辨别真实性。
                </p>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">如何界定社区内容的版权问题？</h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  向选课社区提交点评时，你同意向社区提供对你提交的点评内容的永久、不可撤回、非独占、全球有效无限制的许可。你依然享有你提交的内容的全部版权。
                </p>
                <p>
                  任何人（除了原始所有权人）不得在未经社区许可的条件下，转载社区内容（包括全部或部分内容）。
                </p>
                <p>
                  你在提交点评时，授权社区以一切法律、技术途径代理保护你所提交的内容的版权，包括但不限于向任何未经许可的转载媒介进行起诉和发送
                  DMCA 请求。
                </p>
              </div>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">选课社区收集我的多少信息？</h2>
              <p className="text-body leading-7 text-muted-foreground">
                请参考关于中“隐私”一节。
              </p>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">如何联系你们？</h2>
              <p className="text-body leading-7 text-muted-foreground">
                请通过反馈或者邮件{" "}
                <a
                  href={`mailto:${brand.feedbackEmail}`}
                  className="font-medium text-primary hover:underline"
                >
                  {brand.feedbackEmail}
                </a>{" "}
                向社区提出意见和建议。
              </p>
            </section>

            <section className="space-y-3 p-4">
              <h2 className="text-item-title">我是课程老师……</h2>
              <div className="space-y-2 text-body leading-7 text-muted-foreground">
                <p>
                  <span className="font-medium text-foreground">
                    我希望回复某一个关于我的点评。
                  </span>
                  感谢你的重视，我们随时欢迎老师也参与选课社区。请使用学校邮箱发信到{" "}
                  <a
                    href={`mailto:${brand.feedbackEmail}`}
                    className="font-medium text-primary hover:underline"
                  >
                    {brand.feedbackEmail}
                  </a>
                  ，并提供希望回复的点评和你的回复。确认身份后我们可以将你的回复与点评一起呈现。
                </p>
                <p>
                  <span className="font-medium text-foreground">
                    我认为课程点评中存在虚假内容。
                  </span>
                  请使用学校邮箱发信到{" "}
                  <a
                    href={`mailto:${brand.feedbackEmail}`}
                    className="font-medium text-primary hover:underline"
                  >
                    {brand.feedbackEmail}
                  </a>
                  ，并提供相关点评和澄清内容。我们希望能够协助你澄清。
                </p>
              </div>
            </section>
          </div>
        </div>
      </PageShell>
    </>
  )
}
