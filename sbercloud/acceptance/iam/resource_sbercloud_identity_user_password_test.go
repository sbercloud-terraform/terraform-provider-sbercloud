package iam

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/sbercloud-terraform/terraform-provider-sbercloud/sbercloud/acceptance"
	
)

func TestAccV3UserPassword_basic(t *testing.T) {
	var (
		resourceName = "sbercloud_identity_user_password.test"
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acceptance.TestAccPreCheck(t)
			acceptance.TestAccPreCheckV3UserPassword(t)
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccV3UserPassword_basic_step1(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
				),
			},
			{
				Config: testAccV3UserPassword_basic_step2(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
				),
			},
		},
	})
}

func testAccV3UserPassword_basic_step1() string {
	return fmt.Sprintf(`
resource "sbercloud_identity_user_password" "test" {
  original_password = "%[1]s"
  password          = "%[2]s"
}
`, acceptance.SBC_IDENTITY_ORIGINAL_PASSWORD, acceptance.SBC_IDENTITY_NEW_PASSWORD)
}

func testAccV3UserPassword_basic_step2() string {
	return fmt.Sprintf(`
// change the password to the original password

resource "sbercloud_identity_user_password" "test" {
  original_password = "%[1]s"  
  password          = "%[2]s"

  enable_force_new = true
}
`, acceptance.SBC_IDENTITY_NEW_PASSWORD, acceptance.SBC_IDENTITY_ORIGINAL_PASSWORD)
}