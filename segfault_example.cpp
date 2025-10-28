#include <iostream>

int main() {
    std::cout << "About to cause a segmentation fault..." << std::endl;

    // Dereference a null pointer - this will cause a segfault
    int* null_ptr = nullptr;
    *null_ptr = 42;

    std::cout << "This line will never be reached" << std::endl;
    return 0;
}
