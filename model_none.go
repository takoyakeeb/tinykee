//go:build !takoyaki8 && !takoyaki0

package main

import _ "embed" // 下の go:embed を使うために必要

// このファイルは、機種のタグ(-tags takoyaki8 など)を付け忘れたときに、ビルドをわざと止めるためのもの。
// 1行目の条件により、どの機種のタグもないときだけ使われる。タグの名前を打ち間違えたときも、ここで止まる。
// go:embed は、ファイルの中身を変数に入れる指示。実際にはないファイル名をわざと書いている。
// コンパイルの前に「そのファイルがない」というエラーで止まるので、ほかのエラーに埋もれず、この文だけが表示される。
// 使える機種の名前は、model_<機種名>.go のファイル名で分かる。
// 機種を足すときは、1行目に「&& !<機種名>」を足す(足し忘れると、その機種のビルドもここで止まる)。
//
//go:embed "no model selected: add -tags <keyboard-name> (see model_*.go)"
var noModelSelected string
