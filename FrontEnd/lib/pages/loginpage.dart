
import 'package:material_ui/material_ui.dart';

class Loginpage extends StatelessWidget {
  const Loginpage({super.key, required this.Title});

  final String Title;

  void hey(){
    
  }

  @override
  Widget build(BuildContext context,) {
    return Scaffold(
      body: 
        Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                LoginInterface(onPressed: VoidCallbackAction.new,),
            ],)
          ],
        ),
    );
  }  

}

class LoginInterface extends StatefulWidget{
  const LoginInterface({super.key, required this.onPressed});

  
  final VoidCallback onPressed;


  @override
  State<StatefulWidget> createState(){
    return _LoginInterface();
  }
}

class _LoginInterface extends State<LoginInterface>{

  void _callError(String err){
    setState(() {
      
    });
  }

  @override
  Widget build(BuildContext context){
    return Card(
      color: Colors.lightBlue,
      child: Padding(
        padding: const EdgeInsets.all(12.0),
        child: Column(
          children: [
            Row(
              children: [
                CustomInputField(hintText: "Email"),
                Container(width: MediaQuery.of(context).size.width/32,),
                CustomInputField(hintText: "Password")
              ],
            ),
            Container(height: 20,),
            ElevatedButton(onPressed: null,
              style: ElevatedButton.styleFrom(
                elevation: 130,
                backgroundColor: Colors.lightGreen,
                foregroundColor: Colors.green,
                shadowColor: Colors.black26,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(5),
                ),
              ),
              child: Text("Login",
                style: TextStyle(
                  fontWeight: FontWeight.bold,
                  color: Colors.black87,
                ),
              ),
            ),
            Container(height: 10, width: 10,),
            CustomButton(text: "AI", onPressed: VoidCallbackAction.new )
          ],
        ),
      ),
    );
  }
}

class CustomButton extends StatelessWidget {
  final String text;
  final VoidCallback onPressed;

  const CustomButton({
    super.key,
    required this.text,
    required this.onPressed,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 38,
      child: ElevatedButton(
        onPressed: onPressed,
        style: ElevatedButton.styleFrom(
          backgroundColor: const Color(0xFF7052B5),
          foregroundColor: Colors.white,
          elevation: 30,
          shadowColor: Colors.black54,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(5),
          ),
        ),
        child: Text(
          text,
          style: const TextStyle(
            fontSize: 12,
            fontWeight: FontWeight.w500,
          ),
        ),
      ),
    );
  }
}


class CustomInputField extends StatelessWidget {
  final String hintText;
  final TextEditingController? controller;

  const CustomInputField({
    super.key,
    required this.hintText,
    this.controller,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 48,
      width: (MediaQuery.of(context).size.width/4),
      decoration: BoxDecoration(
        color: const Color(0xFF393445),
        borderRadius: BorderRadius.circular(5),
        border: Border.all(
          color: const Color(0xFF403A4D),
          width: 1,
        ),
      ),
      child: TextField(
        controller: controller,
        style: const TextStyle(
          color: Colors.white,
          fontSize: 13,
        ),
        decoration: InputDecoration(
          hintText: hintText,
          hintStyle: const TextStyle(
            color: Color(0xFF96909F),
            fontSize: 12,
          ),
          contentPadding: const EdgeInsets.symmetric(
            horizontal: 15,
            vertical: 14,
          ),
          border: InputBorder.none,
          enabledBorder: InputBorder.none,
          focusedBorder: InputBorder.none,
        ),
      ),
    );
  }
}