

import 'package:material_ui/material_ui.dart';

class Loginpage extends StatelessWidget {
  const Loginpage({super.key, required this.Title});

  final String Title;

  Widget build(BuildContext context,) {
    return Scaffold(
      appBar: AppBar(backgroundColor: Colors.blue, title: Text(Title, textAlign: TextAlign.center,), ),
    );
  }  

}