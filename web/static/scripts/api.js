/*
	2023, 2024 Kasyanov Nikolay Alexeyevich (Unbewohnte)
*/

const MINloginLEN = 3;
const MINLOGINLEN = 3;
const MINPASSWORDLEN = 5;

async function post(url, json) {
    return fetch(url, {
        method: "POST",
        credentials: "include",
        headers: {
            "Content-Type": "application/json",
        },
        body: JSON.stringify(json)
    })
}

async function doLogin(userInformation) {
    return post("/api/user/login", userInformation)
}

async function postNewCase(newCase) {
    return post("/api/case/create", newCase);
}

async function postNewCoursePart(newPart) {
    return post("/api/part/create", newPart);
}

async function postNewCourse(newCourse) {
    return post("/api/course/create", newCourse);
}

async function postNewUser(newUser) {
    return post("/api/user/create", "", "", newUser)
}

async function uploadThumbnail(file) {
    return post("/api/course/thumbnail/create", file);
}

async function get(url) {
    return fetch(url, {
        method: "GET",
        credentials: "include",
    })
}

async function getUser() {
    return get("/api/user/get", );
}

async function getUserCompletions() {
    return get("/api/completions/get", );
}

async function getCase(caseId) {
    return get("/api/case/get/"+caseId);
}

async function getCourse(courseId) {
    return get("/api/course/get/"+courseId, );
}

async function getAllCourses() {
    return get("/api/course/get/all");
}

async function getCoursePart(partId) {
    return get("/api/part/get/"+partId);
}

async function getAllCourseParts() {
    return get("/api/part/get/all");
}

async function del(url) {
    return fetch(url, {
        method: "POST",
        credentials: "include",
        headers: {
            "Content-Type": "application/json",
        },
    })
}

async function doLogin(userInformation) {
    return post("/api/user/login", userInformation)
}

async function deleteUser() {
    return del("/api/user/delete");
}

async function deleteCourse(courseId, ) {
    return del("/api/course/delete/"+courseId);
}

async function deleteCoursePart(partId) {
    return del("/api/part/delete/"+partId);
}

async function deleteCase(caseId) {
    return del("/api/case/delete/"+caseId);
}

async function update(url, json) {
    return post(url, json);
}

async function updateUser(newUser) {
    return update("/api/user/update", newUser);
}

async function updateCourse(courseId, newCourse) {
    return update("/api/course/update/"+courseId, newCourse);
}

async function updatePart(partId, newPart) {
    return update("/api/part/update/"+partId, newPart);
}

async function updateCase(caseId, newCase) {
    return update("/api/case/update/"+caseId, newCase);
}

async function test(solution) {
    return post("/api/test", solution)
}