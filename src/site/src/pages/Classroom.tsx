import { Link } from 'react-router-dom'
import { CLASSROOM_COURSES, CUSTOM_OFFERS } from '../models/classroom'
import { classroomCoursePath } from '../routes'

// 课堂页：标准课招生卡片在上，企业与高校定制合作在下
function Classroom() {
  return (
    <main>
      <section className="courseSection" aria-labelledby="classroom-title">
        <div className="sectionHead">
          <div>
            <p>Courses</p>
            <h2 id="classroom-title">标准课</h2>
          </div>
          <p className="sectionDesc">按班开设，各班状态见卡片。</p>
        </div>

        <div className="learnGrid">
          {CLASSROOM_COURSES.map((course) => (
            <Link
              key={course.slug}
              to={classroomCoursePath(course.slug)}
              className="learnCard"
            >
              <div className="courseTop">
                <h3>{course.name}</h3>
                <span className="courseStatus">{course.status}</span>
              </div>
              <p className="audience">
                {course.term} · {course.price}
              </p>
              <p className="summary">{course.summary}</p>
              <span className="courseHomeLink" aria-hidden="true">
                查看详情 ›
              </span>
            </Link>
          ))}
        </div>
      </section>

      <section className="courseSection" aria-labelledby="custom-title">
        <div className="sectionHead">
          <div>
            <p>Custom</p>
            <h2 id="custom-title">定制与合作</h2>
          </div>
          <p className="sectionDesc">标准课之外的企业与高校合作，按需求单独洽谈。</p>
        </div>

        <div className="learnGrid customGrid">
          {CUSTOM_OFFERS.map((offer) => (
            <div key={offer.name} className="learnCard">
              <div className="courseTop">
                <h3>{offer.name}</h3>
              </div>
              <p className="summary">{offer.summary}</p>
            </div>
          ))}
        </div>
      </section>
    </main>
  )
}

export default Classroom
